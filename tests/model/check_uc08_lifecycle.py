"""Instantiate independent UC08 lifecycles with controlled scenario operations."""

import json
import re

from check_uc01_workflow import invoke
from check_uc08_workflow import EXECUTOR_BODY, ROOT, obj, strings


def check():
    # Supply the environment only at the workflow's leaf action definitions.
    # Both the approved workflow and the lifecycle run directly from disk.
    contracts = ROOT / "model/behaviour/workflows/UC08/UC08_exercise.sysml"
    source = contracts.read_text().replace("private import ScalarValues::String;",
        "private import ScalarValues::String; private import SequenceFunctions::isEmpty;")
    executor = EXECUTOR_BODY.replace("first start;", "first start; then accept after 1 [SI::s];").replace(
        'if selection.suppliedInputs == "immediateStop" then stopped;',
        'if selection.suppliedInputs == "launchRefused" then refusedLaunch;\n'
        '            if selection.suppliedInputs == "immediateStop" then stopped;',
    ).replace(
        "        then done;\n",
        '        then done;\n'
        '        action refusedLaunch { assign stopCause := "gateway refused launch"; }\n'
        '        then done;\n',
    )
    providers = {
        "CheckExercisePrerequisite": 'assign blocker := if selection.modelKey == "unreadable" ? "read failure" else ();',
        "ResolveScenario": 'assign blocker := (); assign resolvedScenario := selection.scenarioKey;',
        "CheckScenarioStart": 'assign blocker := ();',
        "ExecuteScenario": executor,
    }
    for name, body in providers.items():
        end = source.index("\n    }", source.index("    action def " + name + " {"))
        source = source[:end] + "\n" + body + source[end:]

    # All receivers coexist before the driver inspects any of their replies.
    cases = [
        ("denied", "unreadable", "fast", "blockedBeforeStart", "read failure", []),
        ("refused", "M", "launchRefused", "blockedBeforeStart", "gateway refused launch", []),
        ("early", "M", "immediateStop", "interrupted", "execution interrupted at start", []),
        ("emptyRun", "M", "empty", "completed", "", []),
        ("fastRun", "M", "fast", "completed", "", ["begin", "finish"]),
        ("slowRun", "M", "slow", "completed", "", ["begin", "sample", "sample", "finish"]),
        ("later", "M", "missingLater", "interrupted", "missing downstream behaviour", ["begin"]),
        ("timeout", "M", "timedOut", "interrupted", "timer interrupted execution", ["begin", "sample"]),
        ("retry", "corrected", "fast", "completed", "", ["begin", "finish"]),
    ]
    parts, declarations, inspect, flags = [], [], [], ["-trace", "-schedule", "declared"]
    expected = {}
    for name, model, mode, state, reason, actions in cases:
        request = obj("ScenarioRequest", modelKey=json.dumps(model), scenarioKey='"S"', suppliedInputs=strings([mode]))
        parts.append(f"part {name} {{ exhibit state life : ExerciseInvocationLifecycle {{ in item :>> submitted = {request}; }} }}")
        parts.append(f"state {name}State : ExerciseInvocationLifecycle {{ in item :>> submitted = {request}; }}")
        flags.extend(["-instantiate", "UC08LifeTrace::" + name])
        fields = [
            ("reason", "String[*]", "reply.reason", [reason] if reason else []),
            ("hasRecord", "Boolean", "reply.observations->notEmpty()", state != "blockedBeforeStart"),
            ("actions", "String[*] ordered nonunique", "reply.observations.actionOrder", actions),
            ("states", "String[*]", "reply.observations.stateChanges", ["entered S " + mode] if actions else []),
            ("outputs", "String[*]", "reply.observations.outputs", [model + " " + mode] if actions else []),
        ]
        for field, kind, expr, value in fields:
            pin = name + "_" + field
            declarations.append(f"out attribute {pin} : {kind};")
            inspect.append(f"assign {pin} := {name}.life.{expr};")
            expected[pin] = value
    declarations.append("out attribute bothInFlight : Boolean;")
    expected["bothInFlight"] = True
    source += """package UC08LifeTrace { private import SysengUC08Lifecycle::*;
        private import SysengUC08Exercise::*; private import ScalarValues::*;
        private import SequenceFunctions::*;
    """ + "\n".join(parts + ["action drive {", *declarations, "first start;",
        "then action during { assign bothInFlight := fastRun.life.reply->isEmpty() and slowRun.life.reply->isEmpty(); }",
        "then accept after 2 [SI::s]; then action inspect {", *inspect, "} then done; } }"])
    sources = [p for p in sorted((ROOT / "model").rglob("*.sysml")) if p != contracts]
    report, = invoke("sysml", sources, flags + ["-action", "UC08LifeTrace::drive", "-advance", "3"], source)
    for name, _, mode, state, _, actions in cases:
        state_name = f"UC08LifeTrace::{name}State"
        result, = invoke("sysml", sources, ["-trace", "-state", state_name, "-advance", "2"], source)
        assert result["subject"] == f"UC08LifeTrace::{name}State"
        lines = "\n".join(result["lines"])
        moves = re.findall(r"transition: (\w+) -> (\w+)", lines)
        assert moves == [("evaluating", state)], (name, moves)
        assert "Current state: " + state in lines
        tokens = re.findall(r"token \d+@(\w+)", lines)
        steps = ["readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario"]
        replies = ["reportUnreadable", "reportLaunchFailure", "returnCompleted", "reportInterruption"]
        leaf = "reportLaunchFailure" if mode == "launchRefused" else {
            "blockedBeforeStart": "reportUnreadable", "completed": "returnCompleted",
            "interrupted": "reportInterruption",
        }[state]
        path = (steps[:1] if leaf == "reportUnreadable" else steps) + [leaf]
        assert [t for t in tokens if t in steps + replies] == path
        observed = {"beginScenario": "begin", "sampleOnce": "sample", "sampleAgain": "sample", "finishScenario": "finish"}
        assert [observed[t] for t in tokens if t in observed] == actions
        assert lines.count("stmt assign reply") == 1
        assert lines.index("@" + leaf) < lines.index("stmt assign reply") < lines.index("transition: evaluating")
    # A result with neither observations nor a reason must fail at the launch outcome decision.
    faulty = source.replace("assign observed := new RunObservations(", "assign observed := if true ? () else new RunObservations(")
    try:
        invoke("sysml", sources, ["-trace", "-state", "UC08LifeTrace::emptyRunState", "-advance", "2"], faulty)
    except SystemExit as error:
        assert "decision node runRoute has no true guard" in str(error), error
    else:
        raise AssertionError("The workflow accepted a launch result with neither observations nor a reason")
    actual = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in expected}
    for pin, value in expected.items():
        got = actual[pin]
        if isinstance(value, list) and not isinstance(got, list):
            got = [] if got is None else [got]
        assert value == got, (pin, value, got)
    print(f"{len(cases)} UC08 lifecycle instances and malformed-reply guard check passed")


if __name__ == "__main__":
    check()
