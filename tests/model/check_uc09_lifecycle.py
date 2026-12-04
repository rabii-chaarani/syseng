"""Inspect native UC09 state entry, reply identity, completion and instance isolation."""
import json
import re
from check_uc01_workflow import run_sysml
from check_uc09_workflow import Q, ROOT, obj, seq


def endpoint(identity, kind="function", outside=False):
    return obj("TraceEndpoint", selectionKey=Q("selected"), endpointId=Q(identity),
               endpointKind=f"EndpointKind::{kind}Endpoint", knownOutside=str(outside).lower())


def edge(function, action, valid=True):
    return obj("RealisationEvidence", functionId=Q(function), actionId=Q(action),
               establishedInScope=str(valid).lower())


def check(reverse):
    evidence = [edge("f", "a"), edge("f", "b"), edge("g", "a"),
                edge("f", "related", False), edge("related", "a", False)]
    # Every instance uses the same selection key. Different evidence must survive
    # all later initializations, including a correction after ambiguous resolution.
    cases = [
        ("forward", [endpoint("f")], evidence, ["a", "b"], None),
        ("fromAction", [endpoint("a", "action")], evidence, ["f", "g"], None),
        ("missing", [], evidence, [], "clarify"),
        ("ambiguous", [endpoint("f"), endpoint("g")], evidence, [], "clarify"),
        ("corrected", [endpoint("f")], [edge("f", "fresh")], ["fresh"], None),
        ("inScope", [endpoint("f")], [edge("f", "unsupported", False)], [], "gap"),
        ("outside", [endpoint("other", outside=True)], evidence, [], "outside"),
        ("unknown", [endpoint("unknown")], [], [], "gap"),
    ]
    if reverse:
        cases.reverse()
    parts, outputs, reads, args, expected = [], [], [], [], {}
    for name, endpoints, candidates, counterparts, outcome in cases:
        parts.append(f"""part {name} {{ exhibit state life : UC09InvocationLifecycle {{
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = {seq(endpoints)};
            ref item :>> submittedCandidates = {seq(candidates)};
        }} }}""")
        args.extend(["-instantiate", "UC09Fixture::" + name])
        for field, values in (("counterparts", counterparts),
                              ("clarificationFor", ["selected"] if outcome == "clarify" else []),
                              ("traceGapFor", ["selected"] if outcome in ("gap", "outside") else []),
                              ("outsideScopeFor", ["selected"] if outcome == "outside" else [])):
            pin = f"{name}_{field}"
            outputs.append(f"out attribute {pin} : String[*];")
            reads.append(f"assign {pin} := {name}.life.retainedReply.{field};")
            expected[pin] = sorted(values)
    source = "\n".join(["package UC09Fixture { private import SysengUC09Lifecycle::*;",
                        "private import ScalarValues::*; private import SysengUC09TraceEvidence::*;",
                        *parts, "action inspect {", *outputs, "first start; then accept after 1 [SI::s];",
                        "then action readReplies {", *reads, "} then done; } }"])
    # Initialization traces are in top-level output, outside the action check.
    command = ["sysml", "-no-record-cache", "-warnings-as-errors", "-format", "json",
               "-trace", "-schedule", "declared", *args, "-action", "UC09Fixture::inspect",
               "-advance", "2", str(ROOT / "model"), "-"]
    result = run_sysml(command, source)
    report = json.loads(result.stdout)
    assert result.returncode == 0 and not report["diagnostics"], (report["errors"], report["diagnostics"])
    action, = report["checks"]
    assert action["status"] == "holds", action
    trace = "\n".join(report["output"])
    for name, _, _, counterparts, outcome in cases:
        start = trace.index("[trace] enter: evaluating (entry action)")
        end = trace.index("✓ Created instance of UC09Fixture::" + name + "\n", start)
        entry, trace = trace[start:end], trace[end:]
        branches = re.findall(r"token \d+@(resolveSelection|requestClarification|qualifyLinks|"
                              r"presentCounterparts|reportGap|present)\b", entry)
        path = ["resolveSelection", "requestClarification"] if outcome == "clarify" else [
            "resolveSelection", "qualifyLinks", "presentCounterparts" if counterparts else "reportGap", "present"]
        assert branches == path, (name, branches, path)
        writes = re.findall(r"stmt assign retainedReply\n\[trace\]\s+eval chain reply -> (instance#\d+)", entry)
        assert len(writes) == 1, (name, writes)
        after_write = entry.split("stmt assign retainedReply", 1)[1]
        assert re.search(r"leave action node: state behavior evaluate.*eval feature retainedReply -> " +
                         writes[0] + r"\b.*eval invoke notEmpty -> true.*enter: answered", after_write, re.S), name
        assert re.findall(r"transition: (\w+ -> \w+)", entry) == ["evaluating -> answered"], name
    assert "transition:" not in trace and all("transition:" not in line for line in action["lines"])
    actual = {p["name"]: json.loads(p["value"]) for p in action["values"]}
    for pin, values in expected.items():
        value = actual[pin]
        assert sorted(value if isinstance(value, list) else [] if value is None else [value]) == values, (pin, value)
    print(f"{len(cases)} retained replies and ordered lifecycle traces passed (reverse={reverse})")


if __name__ == "__main__":
    check(False)
    check(True)
