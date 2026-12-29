"""Serialize results from the planning compiler APIs used by the Go traceability audit."""
from collections import defaultdict
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[3] / "planning"))
import go_compiler_binding_check as verifier
from go_compiler_action_bindings import route_bindings
from go_compiler_contracts import Catalog
from go_compiler_graphs import definitions, export_behaviors
from go_compiler_model import discover, export_model, resolve_connections


def observe(r):
    root = Path.cwd()
    if r["operation"] == "legacy":
        return verifier.audit_go_bindings(root, r["sysml"], r["go"], pr1_baseline=r["pr1"],
                                          required_model_sha256=r["revision"])
    if r["operation"] == "runtime":
        return verifier.runtime_inputs(root)[0]
    if r["operation"] == "installed":
        verifier._validate_bindings(r["rows"], r["sources"])
        return verifier.runtime_inputs(root)[0]
    scratch = Path(r["snapshot"])
    sources = [Path(p) for p in r["files"]]
    fingerprint, runtime = verifier.runtime_inputs(root)
    verifier._parse_runtime(Path(r["go"]), root, runtime, scratch)
    model = export_model(r["sysml"], scratch, sources)
    components = discover(model)
    contracts = Catalog(model, components, {}, resolve_connections(model, components))
    rendered = {"/".join(p): text for p, text in contracts.render(r["revision"]) if "/".join(p) in r["paths"]}
    graphs = export_behaviors(r["sysml"], scratch, sources, model, components)
    records = definitions(graphs)
    actions = {key: value for (kind, key), value in records.items() if kind == "actions"}
    tables = {"actions": actions, "aliases": {},
              "providers": [k for k, a in actions.items() if not a.get("nodes")],
              "machines": {k: v for (kind, k), v in records.items() if kind == "states"}}
    routes = []
    for component in components:
        index = defaultdict(dict, r["locations"].get("/".join(("src", *component.path)), {}))
        for behavior in component.behaviors:
            if behavior.kind == "state":
                routes.extend(route_bindings(model, component.occurrence, behavior, tables,
                                             index, index[behavior.qualified]))
    elements = [{k: e.get(k) for k in ("@id", "@type", "declaredName", "declaredShortName",
                                        "qualifiedName", "sysx:sourceLine")} for e in model.elements.values()]
    return dict(elements=elements, routes=routes, rendered=rendered, graphs=len(graphs),
                kinds=[a["kind"] for a in actions.values()], fingerprint=fingerprint)


print(json.dumps(observe(json.load(sys.stdin))))
