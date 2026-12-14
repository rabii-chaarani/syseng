"""Drive UC06 invocation instances, inspect dispatch, workflow order and retained replies."""
import json
import re

from check_uc01_workflow import invoke
from check_uc06_workflow import CONTEXT, EMPTY, FIELDS, PARTIAL, RELATION, ROOT, feature, obj, seq, strings


def main():
    current = feature("A", CONTEXT, (RELATION,))
    partial = feature("A", PARTIAL, (RELATION,))
    stale = feature("Old", (("obsolete",), (), (), ()))

    def payload(selection, symptoms, features):
        request = obj("InvestigationRequest", selection=strings(selection), symptoms=strings(symptoms))
        return obj("InvestigationSubmission", request=request, features=seq((stale, *features)))

    good = payload(("A",), ("stuck",), [current])
    missing = payload((), (), [partial])
    cases = [
        (good, missing, None, CONTEXT, True),
        (missing, good, "missing selection", None, False),
        (payload(("absent",), (), [current]), None, "no matching feature", None, False),
        (payload(("A",), (), [partial, current]), None, "ambiguous selection", None, False),
        (payload(("A",), ("stuck",), [partial]), None, None, PARTIAL, True),
        (payload(("A",), ("unexpected",), [partial]), None, None, PARTIAL, False),
        (payload(("A",), (), [current]), None, None, CONTEXT, False),
        (payload(("A",), ("stuck",), [feature("A", EMPTY)]), None, None, EMPTY, False),
    ]
    parts, sends, pins, observe, moves, expected_actions = [], [], [], [], [], []
    expected = {}
    flags = ["-trace", "-schedule", "declared"]
    for i, (first, extra, reason, context, comparison) in enumerate(cases):
        name = f"call{i}"
        parts.append(f"part {name} {{ exhibit state life : InvestigationInvocationLifecycle; }}")
        flags.extend(["-instantiate", "UC06States::" + name])
        for event in [first, extra] if extra else [first]:
            sends.append(f"then send {event} to {name};")
        terminal = "clarificationReturned" if reason else "contextReturned"
        moves.extend([("awaitingSubmission", "investigating"), ("investigating", terminal)])
        expected_actions.extend(["resolve", "returnClarification" if reason else "returnContext"])

        def check(field, expr, value, kind="String[*]"):
            pin = f"{name}_{field}"
            pins.append(f"out attribute {pin} : {kind};")
            observe.append(f"assign {pin} := {name}.life.{expr};")
            expected[pin] = value

        check("hasContext", "context->notEmpty()", reason is None, "Boolean")
        check("reason", "clarification", [reason] if reason else [])
        for field, values in zip(FIELDS, context or ((),) * 4):
            check(field, "context." + field, sorted(values))
        check("observed", "context.comparisons.observation", ["stuck"] if comparison else [])
        check("expected", "context.comparisons.expected", ["ready"] if comparison else [])
        if extra:
            check("selection", "acceptedSubmission.request.selection", ["A"] if i == 0 else [])
            check("symptoms", "acceptedSubmission.request.symptoms", ["stuck"] if i == 0 else [])
            check("retainedFunctions", "acceptedSubmission.features.functions", ["close", "open"] if i == 0 else [])

    fixture = "\n".join(["package UC06States {", "private import SysengUC06Lifecycle::*;",
                         "private import SysengUC06Evidence::*;", "private import ScalarValues::*;",
                         "private import SequenceFunctions::*;", *parts, "action exercise {", *pins,
                         "first start;", *sends, "then accept after 1 [SI::s];", "then action inspect {",
                         *observe, "}", "then done;", "}", "}"])
    flags.extend(["-action", "UC06States::exercise", "-advance", "2"])
    report, = invoke("sysml", [ROOT / "model"], flags, fixture)
    trace = "\n".join(report["lines"])
    assert re.findall(r"\[trace\] transition: (\w+) -> (\w+)", trace) == moves
    assert trace.count("InvestigationSubmission was consumed by no transition") == 2
    assert "choice step" not in trace
    actions = [x for x in re.findall(r"token \d+@(\w+)", trace) if x in set(expected_actions)]
    assert actions == expected_actions, actions
    values = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in expected}
    for pin, want in expected.items():
        got = values[pin]
        if isinstance(want, list):
            got = sorted(got) if isinstance(got, list) else [] if got is None else [got]
        assert got == want, (pin, got, want)
    print(f"UC06: {len(cases)} independent lifecycle replies, both dispatch orders and both terminals passed")


if __name__ == "__main__":
    main()
