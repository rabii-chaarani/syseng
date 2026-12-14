"""Resolve executable graph expressions against the same OpenSysML export."""

from collections import defaultdict
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass
import json
from pathlib import Path

from go_compiler_model import command, refs, source_arguments


RELATIONSHIPS = {
    "value": ("value",),
    "guard": ("guardExpression",),
    "condition": ("sysx:condition",),
    "base": ("sysx:target",),
    "trigger": ("sysx:trigger", "sysx:change", "changeExpression", "triggerAction"),
}


@dataclass(frozen=True)
class ExpressionSite:
    behavior: str
    path: tuple
    role: str
    owner: str
    expression: str
    text: str
    source: str
    line: int
    column: int


def export_behaviors(sysml, directory, sources, model, architecture):
    names = {binding.qualified for component in architecture for binding in component.behaviors}
    for component in architecture:
        for binding in component.behaviors:
            if binding.kind == "action":
                definition = model.elements.get(binding.definition, {})
                name = definition.get("qualifiedName")
                if not name:
                    raise ValueError(f"Unresolved performed action definition at {binding.usage}")
                names.add(name)

    return export_names(sysml, directory, sources, names)


def export_names(sysml, directory, sources, names):
    def lower(name):
        graph = json.loads(command(sysml, directory, "-graphs", name, *source_arguments(directory, sources)))
        if graph.get("version") != 1 or graph.get("subject") != name:
            raise ValueError(f"Unexpected OpenSysML graph version or subject for {name}")
        return graph

    with ThreadPoolExecutor(max_workers=4) as pool:
        return tuple(pool.map(lower, sorted(names)))


def definitions(behaviors):
    unique = {}
    for graph in behaviors:
        for kind in ("actions", "states"):
            for record in graph.get(kind) or ():
                key = (kind, record["name"])
                previous = unique.setdefault(key, record)
                if previous != record:
                    raise ValueError(f"Conflicting OpenSysML graph records for {record['name']}")
    return unique


def ancestry(model, element):
    ids = set()
    while element:
        key = element["@id"]
        if key in ids:
            raise ValueError(f"Cyclic model ownership at {key}")
        yield element
        ids.add(key)
        owner = next(iter(refs(element, "owner")), None)
        element = model.elements.get(owner)


def authored(element):
    return element.get("sysx:sourceLine"), element.get("sysx:sourceColumn")


def relationship_owner(chain, role):
    children = set()
    for element in chain:
        if any(children.intersection(refs(element, property_name))
               for property_name in RELATIONSHIPS[role]):
            return element
        children.add(element["@id"])
    return None


def lexical_scope(chain):
    for row in chain:
        scope = (row.get("scope") or row.get("name") or "").rstrip(":")
        if "::" in scope:
            return scope
    raise ValueError("Executable expression has no qualified scope")


class Resolver:
    def __init__(self, model, directory):
        self.directory = Path(directory).resolve()
        self.sources = {}
        self.index = defaultdict(list)
        for element in model.elements.values():
            text = element.get("sysx:sourceText")
            kind = element["@type"]
            if text and ("Expression" in kind or kind.startswith("Literal")):
                chain = tuple(ancestry(model, element))
                self.index[text.strip()].append(chain)

    def position(self, span):
        if not span or not span.get("document"):
            return None
        file = (self.directory / span["document"]).resolve()
        if not file.is_relative_to(self.directory):
            raise ValueError(f"OpenSysML span points outside the model snapshot: {file}")
        if file not in self.sources:
            self.sources[file] = file.read_bytes()
        source = self.sources[file]
        offset = span.get("offset", 0)
        if not 0 <= offset <= len(source):
            raise ValueError(f"Invalid OpenSysML span at {file}:{offset}")
        return file.relative_to(self.directory).as_posix(), source.count(b"\n", 0, offset) + 1, offset - source.rfind(b"\n", 0, offset)

    def resolve(self, behavior, path, role, expression, context):
        text = expression["text"].strip()
        if role == "trigger":
            text = text.removeprefix("when ").strip()
        scope = lexical_scope(context)
        source, line, column = self.position(expression["span"])
        anchor = next((self.position(row.get("decl") or row.get("span")) for row in context
                       if row.get("decl") or (row.get("span") or {}).get("document")), None)
        matches = []
        for chain in self.index[text]:
            depth = next((i for i, node in enumerate(chain) if node.get("qualifiedName") == scope), None)
            if depth is None:
                continue
            owner = relationship_owner(chain, role)
            if owner is None:
                continue
            authored_owner = next((node for node in chain if node.get("sysx:sourceLine")), None)
            if authored_owner is None:
                continue
            owner_line, owner_column = authored(authored_owner)
            document = authored_owner.get("sysx:sourceDocument")
            if document and (self.directory / document).resolve() != self.directory / source:
                continue
            if (owner_line, owner_column) > (line, column):
                continue
            end_line = authored_owner.get("sysx:sourceEndLine")
            if end_line and (line, column) > (end_line, authored_owner["sysx:sourceEndColumn"]):
                continue
            ranking = (anchor != (source, owner_line, owner_column),
                       line - owner_line, abs(column - owner_column), depth)
            matches.append((ranking, owner, chain[0]))
        matches.sort(key=lambda match: match[0])
        if not matches or len(matches) > 1 and matches[0][0] == matches[1][0]:
            raise ValueError(f"{source}:{line}:{column}: cannot resolve {role} {text!r} in {scope}")
        _, owner, element = matches[0]
        return ExpressionSite(behavior, path, role, owner["@id"], element["@id"], text, source, line, column)


def resolve_expressions(model, directory, behaviors):
    resolver = Resolver(model, directory)
    sites, errors = [], []

    def visit(behavior, node, path, context):
        if isinstance(node, list):
            for index, value in enumerate(node):
                visit(behavior, value, (*path, index), context)
        if not isinstance(node, dict):
            return
        context = (node, *context)
        for key, value in node.items():
            location = (*path, key)
            if isinstance(value, dict) and {"text", "span"} <= value.keys():
                try:
                    if key not in RELATIONSHIPS:
                        raise ValueError(f"Unrecognized executable expression role {key!r} in {behavior}")
                    sites.append(resolver.resolve(behavior, location, key, value, context))
                except ValueError as error:
                    errors.append(str(error))
            else:
                visit(behavior, value, location, context)

    for (_, name), graph in sorted(definitions(behaviors).items()):
        visit(name, graph, (), ())
    if errors:
        raise ValueError(f"{len(errors)} unresolved executable expressions:\n" + "\n".join(errors))
    return tuple(sites)
