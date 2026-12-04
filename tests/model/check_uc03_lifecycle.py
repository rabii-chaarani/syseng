"""Drive native UC03 invocation states and inspect their retained replies."""

import json
import re

from check_uc01_workflow import invoke
from check_uc03_workflow import FIELDS, LABELS, MODEL_MEMBERS, ROOT, component, obj, submitted


def check(mode):
    good = submitted(component("Core"))
    unreadable = submitted(readable=False)
    ambiguous = submitted(component("Core"), component("Core"))
    partial = submitted(component("Core", ("folders",)))
    changed = submitted(component("Core", ("folders",), missing=("modules",)))
    receivers, sends, outputs, observations, moves = [], [], [], [], []
    expected = {}
    ignored = 0

    def call(model, selection="Core", reason=None, gaps=(), extra=None):
        nonlocal ignored
        name = f"invocation{len(receivers)}"
        receivers.append(name)
        terminal = "failureReported" if reason else "structureReturned"
        moves.extend([("awaitingSubmission", "evaluating"), ("evaluating", terminal)])

        def send(source, key):
            payload = obj("GenerationRequest", submittedModel=source, selection=json.dumps(key),
                          intendedUse=f"StructureUse::{mode}")
            sends.append(f"then send {payload} to {name};")

        send(model, selection)
        if extra:
            send(*extra)
            ignored += 1

        life = name + ".life"
        def observe(field, kind, expr, value):
            pin = f"{name}_{field}"
            outputs.append(f"out attribute {pin} : {kind};")
            observations.append(f"assign {pin} := {life}.{expr};")
            expected[pin] = value

        observe("key", "String", "currentRequest.selection", selection)
        observe("structurePresent", "Boolean", "structure->notEmpty()", reason is None)
        observe("failurePresent", "Boolean", "failure->notEmpty()", reason is not None)
        if reason:
            observe("reason", "String", "failure.reason", reason)
            keys = [selection] if reason in ("no matching component", "multiple matching components") else []
            observe("selection", "String[*]", "failure.unresolvedSelection", keys)
            observe("gaps", "String[*]", "failure.unresolvedCategories", list(gaps))
        else:
            observe("use", "Boolean", f"structure.intendedUse == StructureUse::{mode}", True)
            for field, members in zip(FIELDS, MODEL_MEMBERS):
                observe(field, "String[*]", "structure." + field, list(members))

    # Opposite dispatch orders on a shared receiver. Observe the retained winner after both.
    call(good, extra=(unreadable, "Ignored"))
    call(unreadable, "First", "unreadable model", extra=(good, "Core"))
    # A corrected submission gets a fresh receiver. Both old and new replies remain observable.
    call(good, "Unknown", "no matching component")
    call(good)
    call(ambiguous, reason="multiple matching components")
    call(good)
    for field in FIELDS:
        call(submitted(component("Core", (field,))), reason="unresolved categories", gaps=(LABELS[field],))
    call(partial, reason="unresolved categories", gaps=("folders",))
    call(changed, reason="unresolved categories", gaps=("folders", "modules"))

    parts = [f"part {name} {{ exhibit state life : UC03InvocationLifecycle; }}" for name in receivers]
    source = "\n".join(["package StateFixture {", "private import SysengUC03Lifecycle::*;",
                       "private import SysengUC03Structure::*;", "private import ScalarValues::*;",
                       "private import SequenceFunctions::*;", *parts, "action drive {", *outputs,
                       "first start;", *sends, "then accept after 1 [SI::s];",
                       "then action inspect {", *observations, "}", "then done;", "}", "}"])
    flags = ["-trace", "-schedule", "declared"]
    for name in receivers:
        flags.extend(["-instantiate", "StateFixture::" + name])
    flags.extend(["-action", "StateFixture::drive", "-advance", "2"])
    report, = invoke("sysml", [ROOT / "model"], flags, source)
    lines = report["lines"]
    actual_moves = [m.groups() for line in lines if
                    (m := re.match(r"\[trace\] transition: (\w+) -> (\w+)", line))]
    assert actual_moves == moves, (mode, actual_moves)
    assert sum("GenerationRequest was consumed by no transition" in line for line in lines) == ignored
    assert not any("choice step" in line for line in lines)
    tokens = re.findall(r"token \d+@(\w+)", "\n".join(lines))
    assert tokens.count("identify") == len(receivers)
    assert tokens.count("reply") + tokens.count("returnFailure") == len(receivers)
    actual = {pin["name"]: json.loads(pin["value"]) for pin in report["values"]}
    for key, value in expected.items():
        result = actual[key]
        if isinstance(value, list):
            result = result if isinstance(result, list) else [] if result is None else [result]
            result, value = sorted(result), sorted(value)
        assert result == value, (mode, key, result, value)
    print(f"{mode}: {len(receivers)} lifecycle traces and {ignored} extra submissions passed")


if __name__ == "__main__":
    check("setup")
    check("comparison")
