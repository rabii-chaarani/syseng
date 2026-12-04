"""Execute native UC05 lifecycle transitions and inspect every retained reply."""
import json
import re

from check_uc01_workflow import invoke
from check_uc05_workflow import ACTIONS, ROOT, obj, part, seq


def request(*parts, readable=True, usable=True, language="C"):
    return obj("SourceRequest", modelReadable=str(readable).lower(),
               languageUsable=str(usable).lower(), targetLanguage=json.dumps(language),
               parts=seq(parts))


def main():
    receivers, sends, outputs, inspections, transitions, actions = [], [], [], [], [], []
    expected = {}
    ignored = 0

    def case(payload, terminal, *, files=(), language=(), remaining=(), gaps=(),
             dependencies=(), blockers=(), invalid=False, extra=None):
        nonlocal ignored
        name = f"invocation{len(receivers)}"
        receivers.append(name)
        sends.append(f"then send {payload} to {name};")
        if extra:
            sends.append(f"then send {extra} to {name};")
            ignored += 1
        transitions.extend([("awaitingSubmission", "evaluating"), ("evaluating", terminal)])
        actions.append("checkInputs")
        if invalid:
            actions.append("reportInputBlockers")
        else:
            actions.append("assessOutputs")
            if files:
                actions.append("generateFiles")
                if terminal == "deliveredIncomplete":
                    actions.append("markIncomplete")
                actions.append("deliver")
            else:
                actions.append("reportZeroFiles")
        for field, kind, value in (
            ("returnedFiles", "String[*]", files), ("remainingImplementation", "String[*]", remaining),
            ("affectedParts", "String[*]", gaps), ("unresolvedDependencies", "String[*]", dependencies),
            ("replyLanguage", "String[*]", language), ("blockers", "String[*]", blockers),
            ("incomplete", "Boolean", terminal == "deliveredIncomplete")):
            pin = f"{name}_{field}"
            outputs.append(f"out attribute {pin} : {kind};")
            inspections.append(f"assign {pin} := {name}.life.reply.{field};")
            expected[pin] = value

    working = part("Main", True, ("main.c",))
    stub = part("Adapter", fallback=("adapter.h",))
    gap = part("Driver", missing=("Device",))
    good = request(working)
    bad = request(readable=False)
    # Opposite first-dispatch orders and a fresh corrected instance after each input failure.
    case(bad, "blocked", blockers=("unreadable model",), invalid=True, extra=good)
    case(good, "delivered", files=("main.c",), language=("C",), extra=bad)
    case(request(working, usable=False), "blocked", blockers=("unusable target language",), invalid=True)
    case(request(part("Fixed", True, ("fixed.rs",)), language="Rust"), "delivered",
         files=("fixed.rs",), language=("Rust",))
    case(request(readable=False, usable=False), "blocked",
         blockers=("unreadable model", "unusable target language"), invalid=True)
    case(request(stub), "delivered", files=("adapter.h",), remaining=("adapter.h",), language=("C",))
    case(request(stub, working, gap), "deliveredIncomplete", files=("adapter.h", "main.c"),
         remaining=("adapter.h",), gaps=("Driver",), dependencies=("Device",), language=("C",), extra=bad)
    case(request(gap), "blocked", blockers=("model gaps",), gaps=("Driver",), dependencies=("Device",))
    case(request(), "blocked", blockers=("empty generation scope",))

    parts = [f"part {name} {{ exhibit state life : UC05InvocationLifecycle; }}" for name in receivers]
    source = "\n".join(["package UC05StateTrace {", "private import SysengUC05Lifecycle::*;",
                        "private import SysengUC05Evidence::*;", "private import ScalarValues::*;",
                        *parts, "action drive {", *outputs, "first start;", *sends,
                        "then accept after 1 [SI::s];", "then action inspect {", *inspections,
                        "}", "then done;", "}", "}"])
    flags = ["-trace", "-schedule", "declared"]
    for name in receivers:
        flags.extend(["-instantiate", f"UC05StateTrace::{name}"])
    report, = invoke("sysml", [ROOT / "model"], flags + ["-action", "UC05StateTrace::drive", "-advance", "2"], source)
    lines = "\n".join(report["lines"])
    assert re.findall(r"\[trace\] transition: (\w+) -> (\w+)", lines) == transitions
    actual = [t for t in re.findall(r"token \d+@(\w+)", lines) if t in ACTIONS]
    assert actual == actions, (actual, actions)
    assert lines.count("SourceRequest was consumed by no transition") == ignored
    assert "choice step" not in lines
    values = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in expected}
    for name, wanted in expected.items():
        observed = values[name]
        if isinstance(wanted, tuple):
            observed = sorted(observed if isinstance(observed, list) else [] if observed is None else [observed])
            wanted = sorted(wanted)
        assert observed == wanted, (name, observed, wanted)
    print(f"{len(receivers)} lifecycle traces, {len(transitions)} transitions, {ignored} extra dispatches passed")


if __name__ == "__main__":
    main()
