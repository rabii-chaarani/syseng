"""Compile approved SysML documentation and typed exchanges into the shared ledger catalog."""
import hashlib
import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
MANIFEST = "7dd4bd63ef879a5d4c646aaa159a935f3f950bdc6ffae897f27932f96a0bdeb4"


def approved_export(directory):
    raw = (ROOT / ".opensysml-go.json").read_bytes()
    if hashlib.sha256(raw).hexdigest() != MANIFEST:
        raise ValueError("review the new approval inventory before changing the catalog")
    inventory = json.loads(raw)
    digest = hashlib.sha256()
    sources = []
    for path in sorted((ROOT / "model").rglob("*.sysml")):
        name = str(path.relative_to(ROOT).as_posix())
        data = path.read_bytes()
        digest.update(name.encode() + b"\0" + hashlib.sha256(data).digest())
        target = directory / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)
        sources.append(name)
    if digest.hexdigest() != inventory["model"]:
        raise ValueError("model does not match the approved inventory")
    subprocess.run(["sysml", "-convert", "api-json", "-o", "elements.json", *sources],
                   cwd=directory, check=True)
    return inventory, json.loads((directory / "elements.json").read_bytes())


def cases(inventory, elements, docs):
    requirements = {e["declaredShortName"]: e["qualifiedName"] for e in elements.values()
                    if e["@type"] == "RequirementUsage" and e.get("declaredShortName")}
    for case in inventory["verification"]:
        source = elements[case["model"]]["qualifiedName"]
        owner = case["owner"][-1]
        component = "OperationGateway" if owner == "gateway" else owner[0].upper() + owner[1:]
        obligations = [requirements[key] for key in case["requirements"]]
        yield case["id"], dict(owner=component + "." + case["id"].split("-")[1],
                               behavior=" ".join(docs[k] for k in obligations),
                               source=source + "::obj", requirements=obligations,
                               condition=docs[source], expected=docs[source + "::obj"])


def ports(elements):
    for e in elements.values():
        if e["@type"] != "PortUsage" or not e.get("qualifiedName"):
            continue
        if not e.get("input") or not e.get("output"):
            continue
        def types(direction):
            for item in e[direction]:
                feature = elements[item["@id"]]
                for kind in feature["type"]:
                    yield feature["name"] + " (" + elements[kind["@id"]]["qualifiedName"] + ")"
        yield e["qualifiedName"], dict(inputs=list(types("input")), outputs=list(types("output")),
                                      conjugated=e["type"][0]["@id"].endswith("_conjugated"),
                                      contract=e["type"][0]["@id"].removesuffix("_conjugated").replace("__", "::"))


def connections(elements):
    for e in elements.values():
        if e["@type"] == "ConnectionUsage" and e.get("qualifiedName"):
            ends = [elements[item["@id"]] for item in e["relatedElement"]]
            yield e["qualifiedName"], [elements[end["featureTarget"]["@id"]]["qualifiedName"] for end in ends]


def generate():
    with tempfile.TemporaryDirectory() as directory:
        inventory, rows = approved_export(Path(directory))
    elements = {e["@id"]: e for e in rows}
    docs = {e["sysx:positionalName"].rsplit("::", 1)[0]: " ".join(e["body"].split())
            for e in rows if e["@type"] == "Documentation" and "sysx:positionalName" in e}
    workflows = {e["qualifiedName"]: docs[e["qualifiedName"]] for e in rows
                 if e["@type"] in ("ActionDefinition", "StateDefinition", "UseCaseDefinition")
                 and e.get("qualifiedName") in docs
                 and e["qualifiedName"].startswith("SysengUC")
                 and e["qualifiedName"].split("::")[0].endswith(("Workflow", "Lifecycle"))}
    catalog = dict(workflows=workflows, model=inventory["model"], cases=dict(cases(inventory, elements, docs)),
                   ports=dict(ports(elements)), connections=dict(connections(elements)))
    Path(__file__).with_name("catalog.json").write_text(json.dumps(catalog, indent=2, sort_keys=True) + "\n")


if __name__ == "__main__":
    generate()
