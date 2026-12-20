"""Observe UC04 instance creation, terminal transitions, and retained replies."""
import json
import re
from check_uc01_workflow import run_sysml
from check_uc04_workflow import ROOT, strings, submission


def check():
    original = [("Core", []), ("Worker", ["Core"])]
    corrected = [("Service", []), ("Worker", ["Service"])]
    cases = [
        ("original", submission(original), ["Core", "Core/Worker"], None),
        ("empty", submission([]), [], None),
        ("unreadable", submission(original, read="read failed"), [], "read failed"),
        ("layout", submission(original, layout="ambiguous owner"), [], "ambiguous owner"),
        ("both", submission(original, read="read failed", layout="ambiguous owner"), [], "read failed"),
        ("corrected", submission(corrected), ["Service", "Service/Worker"], None),
    ]
    parts, pins, observations, expected = [], [], [], {}
    flags = ["-trace", "-schedule", "declared"]
    for name, model, paths, blocker in cases:
        parts.append(f"part {name} {{ exhibit state life : UC04InvocationLifecycle {{ "
                     f"ref item :>> submission = {model}; }} }}")
        flags.extend(["-instantiate", f"Fixture::{name}"])
        life = f"{name}.life"
        fields = [
            ("present", "Boolean", f"{life}.scaffold->notEmpty()", blocker is None),
            ("reason", "String[0..1]", f"{life}.blocker", blocker or []),
            ("directories", "Integer", f"{life}.scaffold.directories->size()", len(paths)),
        ]
        for i, path in enumerate(paths):
            segments = strings(path.split("/"))
            fields.append((f"path{i}", "Boolean", f"{life}.scaffold.directories->exists "
                           f"{{ in d : DirectoryPlacement; d.segments == {segments} }}", True))
        for label, kind, expression, value in fields:
            pin = f"{name}_{label}"
            pins.append(f"out attribute {pin} : {kind};")
            observations.append(f"assign {pin} := {expression};")
            expected[pin] = value
    # Inspect every instance after the corrected invocation has completed.
    source = "\n".join(["package Fixture {", "private import SysengUC04Lifecycle::*;",
                        "private import SysengUC04Workflow::*;", "private import ScalarValues::*;",
                        "private import SequenceFunctions::*;", "private import ControlFunctions::*;",
                        *parts, "action inspect {", *pins, "first start; then action observe {",
                        *observations, "} then done; } }"])
    inputs = [ROOT / "model" / path for path in (
        "needs", "architecture/system.sysml", "use_cases/UC04.sysml", "requirements/UC04_requirements.sysml",
        "verification/UC04_verification.sysml", "behaviour/workflows/UC04_workflow.sysml",
        "behaviour/state_machines/UC04_lifecycle.sysml")]
    # Creation runs the lifecycle before the inspection action. Its trace is in output.
    proc = run_sysml(["sysml", "-warnings-as-errors", "-no-record-cache", "-format", "json",
                      *flags, "-action", "Fixture::inspect", *inputs, "-"], source)
    report = json.loads(proc.stdout)
    assert proc.returncode == 0 and not report["diagnostics"], (report["diagnostics"], proc.stderr)
    result, = report["checks"]
    assert result["status"] == "holds", result
    actual = {p["name"]: json.loads(p["value"]) for p in result["values"] if p["name"] in expected}
    assert actual == expected, (actual, expected)
    lines = report["output"]
    assert not any("choice step" in line for line in lines)
    starts = [i for i, line in enumerate(lines) if line == "[trace] enter: executing (entry action)"]
    assert len(starts) == len(cases)
    for i, (name, _, _, reason) in enumerate(cases):
        trace = lines[starts[i]:starts[i + 1] if i + 1 < len(starts) else len(lines)]
        terminal = "generationBlocked" if reason else "scaffoldReturned"
        actions = ["readModel", "readRoute"]
        if name in ("unreadable", "both"):
            actions += ["reportReadBlocker"]
        else:
            actions += ["determineLayout", "layoutRoute"]
            actions += ["reportLayoutBlocker"] if reason else ["deriveScaffold", "returnScaffold"]
        actions += ["done"]
        steps = [m[1] for line in trace if (m := re.search(r"token \d+@(\w+)", line))]
        assert steps[:len(actions)] == actions and steps.count("readModel") == 1, (name, steps)
        moves = [line for line in trace if line.startswith("[trace] transition:")]
        assert moves == [f"[trace] transition: executing -> {terminal}"], (name, moves)
        done = next(j for j, line in enumerate(trace) if "token 1@done" in line)
        retained = [line.strip() for line in trace[done + 1:trace.index(moves[0])] if "stmt assign" in line]
        assert retained == ["[trace]   stmt assign scaffold", "[trace]   stmt assign blocker"], retained
    print("6 UC04 lifecycle traces passed, including empty scaffold, read precedence and independent correction")


if __name__ == "__main__":
    check()
