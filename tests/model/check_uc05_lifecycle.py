"""Execute native UC05 lifecycle transitions and inspect every retained reply."""
import json
import re

from check_uc01_workflow import invoke
from check_uc05_workflow import ACTIONS, ROOT, obj, part, seq

CONTENTS = {
    "adapter.h": "int adapt(void);\n",
    "fixed.rs": "fn main() {}\n",
    "main.c": "int main(void) { return 0; }\n",
}


def request(*parts, readable=True, usable=True, language="C"):
    return obj("SourceRequest", modelReadable=str(readable).lower(),
               languageUsable=str(usable).lower(), targetLanguage=json.dumps(language),
               parts=seq(parts))


def submission(payload, files=(), fault=None):
    records = [obj("SourceFile", path=json.dumps(path), contents=json.dumps(CONTENTS[path])) for path in files]
    fields = {"request": payload}
    if records or fault:
        emission = {"files": seq(records)}
        if fault:
            emission["failure"] = json.dumps(fault)
        fields["emission"] = obj("SourceEmission", **emission)
    return obj("SourceInvocationInput", **fields)


def main():
    receivers, sends, outputs, inspections, transitions, actions = [], [], [], [], [], []
    expected = {}
    ignored = 0

    def case(payload, terminal, *, files=(), language=(), remaining=(), gaps=(),
             dependencies=(), blockers=(), invalid=False, extra=None, fault=None, emitted=None):
        nonlocal ignored
        name = f"invocation{len(receivers)}"
        receivers.append(name)
        observed = files if emitted is None else emitted
        sends.append(f"then send {submission(payload, observed, fault)} to {name};")
        if extra:
            sends.append(f"then send {extra} to {name};")
            ignored += 1
        transitions.extend([("awaitingSubmission", "evaluating"), ("evaluating", terminal)])
        actions.append("checkInputs")
        if invalid:
            actions.append("reportInputBlockers")
        else:
            actions.append("assessOutputs")
            if fault:
                actions.extend(("generateFiles", "reportEmissionFault"))
            elif files:
                actions.extend(("generateFiles", "collectFiles"))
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
            default = "false" if field == "incomplete" else "()"
            inspections.append(f"assign {pin} := if {name}.life.reply->notEmpty() ? {name}.life.reply.{field} else {default};")
            expected[pin] = value
        for field, kind, member, value in (
            ("hasReply", "Boolean", "reply->notEmpty()", fault is None),
            ("hasPendingEmission", "Boolean", "pendingEmission->notEmpty()", False),
            ("executionFault", "String[*]", "executionFault", (fault,) if fault else ()),
            ("artifactPaths", "String[*] ordered", "files.path", files),
            ("artifactContents", "String[*] ordered", "files.contents", tuple(CONTENTS[path] for path in files)),
        ):
            pin = f"{name}_{field}"
            outputs.append(f"out attribute {pin} : {kind};")
            inspections.append(f"assign {pin} := {name}.life.{member};")
            expected[pin] = value

    working = part("Main", True, ("main.c",))
    stub = part("Adapter", fallback=("adapter.h",))
    gap = part("Driver", missing=("Device",))
    good = request(working)
    bad = request(readable=False)
    # Opposite first-dispatch orders and a fresh corrected instance after each input failure.
    case(bad, "blocked", blockers=("unreadable model",), invalid=True, extra=submission(good, ("main.c",)))
    case(good, "delivered", files=("main.c",), language=("C",), extra=submission(bad))
    case(request(working, usable=False), "blocked", blockers=("unusable target language",), invalid=True)
    case(request(part("Fixed", True, ("fixed.rs",)), language="Rust"), "delivered",
         files=("fixed.rs",), language=("Rust",))
    case(request(readable=False, usable=False), "blocked",
         blockers=("unreadable model", "unusable target language"), invalid=True)
    case(request(stub), "delivered", files=("adapter.h",), remaining=("adapter.h",), language=("C",))
    case(request(stub, working, gap), "deliveredIncomplete", files=("adapter.h", "main.c"),
         remaining=("adapter.h",), gaps=("Driver",), dependencies=("Device",), language=("C",), extra=submission(bad))
    case(request(gap), "blocked", blockers=("model gaps",), gaps=("Driver",), dependencies=("Device",))
    case(request(), "blocked", blockers=("empty generation scope",))
    case(good, "executionFailed", fault="generation failed", emitted=("main.c",),
         extra=submission(good, ("main.c",)))
    case(good, "delivered", files=("main.c",), language=("C",))

    parts = [f"part {name} {{ exhibit state life : UC05InvocationLifecycle; }}" for name in receivers]
    source = "\n".join(["package UC05StateTrace {", "private import SysengUC05Lifecycle::*;",
                        "private import SysengUC05Evidence::*;", "private import ScalarValues::*;",
                        "private import SysengWorkflowContracts::SourceFile;", "private import SequenceFunctions::*;",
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
    assert lines.count("SourceInvocationInput was consumed by no transition") == ignored
    assert "choice step" not in lines
    values = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in expected}
    for name, wanted in expected.items():
        observed = values[name]
        if isinstance(wanted, tuple):
            observed = observed if isinstance(observed, list) else [] if observed is None else [observed]
            wanted = list(wanted)
            if not name.endswith(("artifactPaths", "artifactContents")):
                observed, wanted = sorted(observed), sorted(wanted)
        assert observed == wanted, (name, observed, wanted)
    print(f"{len(receivers)} lifecycle traces, {len(transitions)} transitions, {ignored} extra dispatches passed")


if __name__ == "__main__":
    main()
