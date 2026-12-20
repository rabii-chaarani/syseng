"""Load OpenSysML's resolved model and discover concrete behavior owners."""

from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[1]
SUBJECT = "SysengSystem::Syseng"
BEHAVIOR = {"PerformActionUsage": "action", "ExhibitStateUsage": "state"}


def snapshot_model(destination, *, root=ROOT):
    sources = sorted((root / "model").rglob("*.sysml"))
    if not sources:
        raise ValueError("No SysML source files found.")
    digest = hashlib.sha256()
    snapshot = []
    for path in sources:
        relative = path.relative_to(root)
        data = path.read_bytes()
        target = destination / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)
        digest.update(relative.as_posix().encode() + b"\0" + hashlib.sha256(data).digest())
        snapshot.append(target)
    return digest.hexdigest(), snapshot


def refs(element, field):
    values = element.get(field)
    if isinstance(values, dict):
        return (values["@id"],) if "@id" in values else ()
    if isinstance(values, list):
        return tuple(value["@id"] for value in values if isinstance(value, dict) and "@id" in value)
    return ()


def lower_bound(model, feature):
    bounds = refs(feature, "multiplicity")
    if not bounds:
        return 1
    bound, = bounds
    entry = model.elements[bound]
    if entry["@type"] == "Multiplicity":
        return 1
    lower = refs(entry, "lowerBound")
    return model.elements[lower[0]]["value"] if lower else 0


def package_values(model, key):
    element = model.elements.get(key, {})
    owners = refs(element, "owner")
    if len(owners) != 1 or model.elements.get(owners[0], {}).get("@type") not in {"Package", "Namespace"}:
        return None, None
    if value := refs(element, "value"):
        identity, = value
        return identity, None
    fields = {}
    for child in refs(element, "ownedMember"):
        member = model.elements[child]
        if not (value := refs(member, "value")):
            continue
        name = member.get("declaredName") or member.get("name")
        if not name:
            redefined = refs(member, "redefinedFeature") or tuple(
                target for relation in refs(member, "ownedRedefinition")
                for target in refs(model.elements[relation], "redefinedFeature")
            )
            base, = redefined
            name = model.elements[base]["declaredName"]
        fields[name], = value
    if fields or (element["@type"] == "ItemUsage" and refs(element, "definition")):
        return None, fields
    return None, None


class Model:
    def __init__(self, elements, library=()):
        self.elements = {element["@id"]: element for element in elements}
        self.library = {element["@id"]: element for element in library}
        self.names = {}
        for element in elements:
            if element.get("qualifiedName"):
                self.names.setdefault(element["qualifiedName"], []).append(element)

    def named(self, qualified, kinds):
        entries = [element for element in self.names.get(qualified, ()) if element["@type"] in kinds]
        if len(entries) != 1:
            raise ValueError(f"Cannot resolve one model element for {qualified}")
        return entries[0]

    def members(self, element):
        field = "member" if "member" in element else "ownedMember"
        for key in dict.fromkeys(refs(element, field)):
            if key in self.elements:
                yield self.elements[key]


@dataclass(frozen=True)
class Behavior:
    kind: str
    usage: str
    qualified: str
    definition: str
    invocation: tuple


@dataclass(frozen=True)
class Component:
    path: tuple
    occurrence: tuple
    definition: str
    behaviors: tuple
    ports: tuple
    connections: tuple


@dataclass(frozen=True)
class Endpoint:
    occurrence: tuple
    component: tuple
    port: str
    definition: str
    conjugated: bool


@dataclass(frozen=True)
class Connection:
    model_id: str
    owner: tuple
    source: Endpoint
    target: Endpoint


def command(sysml, directory, *args, timeout=120):
    result = subprocess.run(
        [sysml, "-quiet", "-no-record-cache", *map(str, args)],
        cwd=directory, capture_output=True, text=True, timeout=timeout,
    )
    if result.returncode:
        raise ValueError(f"OpenSysML exited {result.returncode}: {(result.stderr or result.stdout).strip()}")
    return result.stdout


def source_arguments(directory, sources):
    return [Path(source).resolve().relative_to(Path(directory).resolve())
            if Path(source).is_absolute() else Path(source) for source in sources]


def export_model(sysml, directory, sources, inherited=True):
    graph = directory / "resolved.json"
    library = directory / "library-refs.json"
    membership = ("-inherited-members",) if inherited else ()
    command(sysml, directory, *membership, "-convert", "api-json",
            "-library-references", library, "-o", graph, *source_arguments(directory, sources),
            timeout=300 if inherited else 120)
    with graph.open(encoding="utf-8") as data, library.open(encoding="utf-8") as standard:
        return Model(json.load(data), json.load(standard))


def discover(model, subject=SUBJECT):
    root = model.named(subject, {"PartDefinition"})
    components = []
    paths = set()

    def visit(part, definition, parent, parent_occurrence, ancestors):
        name = part.get("declaredName") or part.get("name") or ""
        path = (*parent, name)
        folded = tuple(segment.casefold() for segment in path)
        if not re.fullmatch(r"[A-Za-z][A-Za-z0-9_]*", name) or folded in paths:
            raise ValueError(f"Invalid or ambiguous component directory: {'/'.join(path)}")
        if definition["@id"] in ancestors:
            raise ValueError(f"Recursive component containment at {'/'.join(path)}")
        paths.add(folded)
        occurrence = (*parent_occurrence, part["@id"])
        behaviors, ports, connections = [], [], []

        def collect(owner, invocation):
            for member in model.members(owner):
                if not member.get("sysx:sourceLine"):
                    continue
                kind = member["@type"]
                if kind in BEHAVIOR:
                    declared = member.get("qualifiedName")
                    types = refs(member, "definition")
                    if not declared or len(types) != 1:
                        raise ValueError(f"Unresolved behavior type at {member['@id']}")
                    behaviors.append(Behavior(
                        BEHAVIOR[kind], member["@id"], declared, types[0], invocation,
                    ))
                elif kind == "PartUsage" and member.get("isComposite"):
                    types = [
                        model.elements[key] for key in refs(member, "definition")
                        if key in model.elements and model.elements[key]["@type"] == "PartDefinition"
                        and model.elements[key].get("sysx:sourceLine")
                    ]
                    if not types:
                        collect(member, (*invocation, member["@id"]))
                    elif len(types) == 1 and not invocation:
                        visit(member, types[0], path, occurrence, (*ancestors, definition["@id"]))
                    else:
                        raise ValueError(f"Ambiguous component type at {member['@id']}")
                elif kind == "PortUsage" and not invocation:
                    ports.append(member["@id"])
                elif kind == "ConnectionUsage" and not invocation:
                    connections.append(member["@id"])

        collect(part, ())
        components.append(Component(path, occurrence, definition["@id"], tuple(behaviors),
                                    tuple(ports), tuple(connections)))

    visit(root, root, (), (), ())
    return sorted(components, key=lambda component: component.path)


def effective_ids(model, key):
    """Include the declarations that the effective feature replaces."""
    seen, pending = set(), [key]
    while pending:
        current = pending.pop()
        if current in seen:
            continue
        seen.add(current)
        pending.extend(refs(model.elements[current], "redefines"))
        for relation in refs(model.elements[current], "ownedRedefinition"):
            link = model.elements[relation]
            pending.extend(refs(link, "redefinedFeature"))
    return seen


def resolve_connections(model, architecture):
    children = {}
    for component in architecture:
        for part in effective_ids(model, component.occurrence[-1]):
            children.setdefault((component.occurrence[:-1], part), []).append(component)

    def resolve(component, key):
        element = model.elements[key]
        chain = refs(element, "chainingFeature") or refs(element, "featureTarget") or (key,)
        for part in chain[:-1]:
            matches = children.get((component.occurrence, part), ())
            if len(matches) != 1:
                raise ValueError(f"Unresolved connection part {part} under {'/'.join(component.path)}")
            component = matches[0]
        matches = [port for port in component.ports if chain[-1] in effective_ids(model, port)]
        if len(matches) != 1:
            raise ValueError(f"Unresolved connection port {chain[-1]} under {'/'.join(component.path)}")
        port, = matches
        types = refs(model.elements[port], "definition")
        if len(types) != 1:
            raise ValueError(f"Unresolved port type for {port}")
        definition = model.elements[types[0]]
        conjugated = definition["@type"] == "ConjugatedPortDefinition"
        canonical, = refs(definition, "owner") if conjugated else types
        return Endpoint(component.occurrence, component.path, port, canonical, conjugated)

    result = []
    for component in architecture:
        for key in component.connections:
            connection = model.elements[key]
            source, = refs(connection, "source")
            target, = refs(connection, "target")
            result.append(Connection(key, component.occurrence,
                                     resolve(component, source), resolve(component, target)))
    return tuple(result)
