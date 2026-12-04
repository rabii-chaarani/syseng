"""Check UC09 reply fields and action order across successive requests."""
import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq

ROOT = Path(__file__).resolve().parents[2]
Q = json.dumps


def run():
    endpoints = seq(obj("TraceEndpoint", selectionKey=Q(key), endpointId=Q(identity),
                        endpointKind=f"EndpointKind::{kind}Endpoint", knownOutside=str(outside).lower())
                    for key, identity, kind, outside in (
                        ("function", "f", "function", False), ("action", "a", "action", False),
                        ("in scope", "empty", "function", False), ("outside", "other", "action", True),
                        ("unknown", "unknown", "function", False)))
    candidates = seq(obj("RealisationEvidence", functionId=Q(f), actionId=Q(a),
                         establishedInScope=str(valid).lower())
                     for f, a, valid in (("f", "a", True), ("f", "b", True), ("g", "a", True),
                                         ("f", "nearby", False), ("related", "a", False),
                                         ("similar.f", "unrelated", True)))
    success = ("function", ["a", "b"])
    cases = [success, ("action", ["f", "g"])]
    for key in ("missing", "in scope", "outside", "unknown"):
        cases.extend([success, (key, [])])

    declarations, steps, expected, paths = [], [], {}, []
    for i, (key, links) in enumerate(cases):
        steps.append(f"""then action call{i} : TraceSelectionWorkflow {{
            in attribute :>> selection = {Q(key)};
            in item :>> endpoints = {endpoints};
            in item :>> candidates = {candidates};
        }}""")
        writes = []
        missing = key == "missing"
        for field, values in (("counterparts", links), ("clarificationFor", [key] if missing else []),
                              ("traceGapFor", [] if links or missing else [key]),
                              ("outsideScopeFor", [key] if key == "outside" else [])):
            pin = f"{field}{i}"
            declarations.append(f"out attribute {pin} : String[*];")
            writes.append(f"assign {pin} := call{i}.reply.{field};")
            expected[pin] = sorted(values)
        steps.append(f"then action inspect{i} {{ " + " ".join(writes) + " }")
        path = ["resolveSelection", "requestClarification"] if missing else [
            "resolveSelection", "qualifyLinks", "presentCounterparts" if links else "reportGap"]
        paths.append(path if missing else [path[0], "assess", *path[1:], "present"])

    source = """package UC09Trace { private import ScalarValues::*;
        private import SysengUC09Workflow::*; private import SysengUC09TraceEvidence::*;
        action exercise { """ + "\n".join(declarations + ["first start;"] + steps + ["then done; } }"])
    report, = invoke("sysml", [ROOT / "model"], ["-trace", "-action", "UC09Trace::exercise"], source)
    actual = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in expected}
    for pin, values in expected.items():
        raw = actual[pin]
        assert sorted(raw if isinstance(raw, list) else [] if raw is None else [raw]) == values, (pin, raw, values)
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    actions = set().union(*paths)
    for i, path in enumerate(paths):
        visited = tokens[tokens.index(f"call{i}") + 1:tokens.index(f"inspect{i}")]
        assert [node for node in visited if node in actions] == path, (i, visited, path)
    print(f"{len(cases)} UC09 invocation traces passed")


if __name__ == "__main__":
    run()
