"""Drive the isolated native test process and validate its framed live evidence."""
import faulthandler
import json
import os
from pathlib import Path
import signal
import subprocess
import sys

ROOT = Path(__file__).resolve().parent
BINARY = str(Path(sys.argv[1]).resolve())
DRIVE = Path(sys.argv[2]).read_text().split(chr(96))[1]
STATE = (ROOT / "state-fixture.sysml").read_text()
SELECTED = DRIVE.rstrip().removesuffix("}") + """
    action selected : Drive;
    action instant { out attribute seen : Integer = 7; }
    action def Ordered {
        in attribute samples : Integer[*] ordered nonunique;
        out attribute recorded : Integer[*] ordered nonunique;
        first start;
        then action capture { assign recorded := samples; }
        then done;
    }
}
"""
NESTED = """
package ProbeLeft {
    private import ScalarValues::Integer;
    action def Branch {
        out attribute result : Integer;
        first start;
        then accept after 2 [SI::s];
        then action shared { assign result := 11; }
        then done;
    }
}
package ProbeRight {
    private import ScalarValues::Integer;
    action def Branch {
        out attribute result : Integer;
        first start;
        then accept after 1 [SI::s];
        then action shared { assign result := 22; }
        then done;
    }
}
package ProbeNested {
    action def Drive {
        first start;
        then fork together;
        action west : ProbeLeft::Branch;
        action east : ProbeRight::Branch;
        join joined;
        succession together then west;
        succession together then east;
        succession west then joined;
        succession east then joined;
        succession joined then done;
    }
}
"""
TERMINAL = {"completed", "interrupted", "notStarted", "unknown"}

def enter_case(run_id, scenario, inputs, source, pause="", command="cancel"):
    request = dict(RunID=run_id, Scenario=scenario, Source=source, Inputs=inputs, PauseOn=pause)
    raw, frames = [], []
    with subprocess.Popen(
        [BINARY, "-test.run", "^TestUC08ProbeProcess$"],
        env=dict(os.environ, OPENSYSML_UC08_EXPERIMENT="1"),
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, cwd=ROOT,
    ) as process:
        try:
            process.stdin.write(json.dumps(request) + "\n")
            process.stdin.flush()
            for line in process.stdout:
                raw.append(line)
                if not line.startswith("{"):
                    continue
                frame = json.loads(line)
                frames.append(frame)
                if pause in (frame["Kind"], frame["Kind"] + ":" + frame["Feature"]):
                    assert process.poll() is None
                    if command == "disconnect":
                        process.kill()
                    else:
                        process.stdin.write(json.dumps(command) + "\n")
                        process.stdin.flush()
            status = process.wait(timeout=5)
            if command == "disconnect":
                expected_disconnect = status != 0 if os.name == "nt" else status == -signal.SIGKILL
                assert expected_disconnect, (status, raw)
                print(f"Post-entry disconnect child exit: {status}")
            else:
                assert status == 0, (status, raw)
        finally:
            if process.poll() is None:
                process.kill()
            (ROOT / f"{run_id}.jsonl").write_text("".join(raw))
    return frames

def verdict(frames, run_id, scenario):
    if any(frame["RunID"] != run_id or frame["Sequence"] != index for index, frame in enumerate(frames, 1)):
        return "executionError"
    if [i for i, frame in enumerate(frames) if frame["Kind"] in TERMINAL] != [len(frames) - 1]:
        return "executionError"
    kind = frames[-1]["Kind"]
    if kind == "notStarted":
        return kind if len(frames) == 1 and frames[0]["Reason"] else "executionError"
    if (kind == "unknown" or frames[0]["Kind"] != "started" or frames[0]["Scenario"] != scenario
        or sum(frame["Kind"] == "started" for frame in frames) != 1):
        return "executionError"
    return kind

def integer(value):
    return int(value["intValue"])

def steps(frames, names):
    return [f for f in frames if f["Kind"] == "step" and f["To"] in names]

def source_step(frames, source, expected_name):
    matches = [f for f in frames if f["Node"] == expected_name]
    assert len(matches) == 1, (expected_name, matches)
    match = matches[0]
    start, end = match["Offset"], match["Offset"] + match["Length"]
    assert match["Document"] == "fixture.sysml" and "action " + match["To"] in source[start:end]
    return match

if hasattr(faulthandler, "dump_traceback_later"):
    faulthandler.dump_traceback_later(45, exit=True)
scenario = "ScenarioExecutionFixture::Drive"
inputs = {"left": {"intValue": "3"}, "right": {"intValue": "7"}}
complete = enter_case("definition", scenario, inputs, DRIVE)
assert verdict(complete, "definition", scenario) == "completed"
assert integer(complete[-1]["Outputs"]["combined"]) == 37
assert [f["To"] for f in steps(complete, {"readFirst", "combine"})] == ["readFirst", "combine"]
source_step(complete, DRIVE, scenario + "::readFirst")
source_step(complete, DRIVE, scenario + "::combine")

selected = "ScenarioExecutionFixture::selected"
reverse = {"left": {"intValue": "7"}, "right": {"intValue": "3"}}
usage = enter_case("usage", selected, reverse, SELECTED)
assert verdict(usage, "usage", selected) == "completed", usage
assert integer(usage[-1]["Outputs"]["combined"]) == 73

instant_name = "ScenarioExecutionFixture::instant"
instant = enter_case("instant", instant_name, {}, SELECTED)
assert verdict(instant, "instant", instant_name) == "completed", instant
assert integer(instant[-1]["Outputs"]["seen"]) == 7

ordered_name = "ScenarioExecutionFixture::Ordered"
ordered_values = {"sequence": {"elements": [{"intValue": str(i)} for i in (3, 7, 3)]}}
ordered = enter_case("ordered-repeated", ordered_name, {"samples": ordered_values}, SELECTED)
assert verdict(ordered, "ordered-repeated", ordered_name) == "completed", ordered
assert ordered[-1]["Outputs"]["recorded"] == ordered_values

absent = "ScenarioExecutionFixture::absent"
refused = enter_case("refusal", absent, {}, DRIVE)
assert verdict(refused, "refusal", absent) == "notStarted"

early = enter_case("cancel-after-admission", scenario, inputs, DRIVE, "started")
assert verdict(early, "cancel-after-admission", scenario) == "interrupted"
assert not steps(early, {"readFirst", "combine"})
assert not any(f["Kind"] == "assign" for f in early)

arrival_source = """
package ProbeArrival {
    private import ScalarValues::Integer;
    action def Drive {
        out attribute observed : Integer;
        action body { assign observed := 19; }
    }
}
"""
arrival_name = "ProbeArrival::Drive"
arrival = enter_case("cancel-after-token-arrival", arrival_name, {}, arrival_source, "step")
assert verdict(arrival, "cancel-after-token-arrival", arrival_name) == "interrupted"
assert [f["Node"] for f in steps(arrival, {"body"})] == [arrival_name + "::body"]
assert not any(f["Kind"] == "assign" for f in arrival)

later = enter_case("cancel-after-assignment", scenario, inputs, DRIVE, "assign:tens")
assert verdict(later, "cancel-after-assignment", scenario) == "interrupted"
writes = [(f["Feature"], integer(f["Value"])) for f in later if f["Kind"] == "assign"]
assert writes == [("tens", 30)]

race = enter_case("completion-before-cancel", scenario, inputs, DRIVE, "completed")
assert verdict(race, "completion-before-cancel", scenario) == "completed"
assert integer(race[-1]["Outputs"]["combined"]) == 37

before_serialization = enter_case("cancel-before-terminal", scenario, inputs, DRIVE, "complete")
assert verdict(before_serialization, "cancel-before-terminal", scenario) == "completed"
assert before_serialization[-2]["Kind"] == "complete" and before_serialization[-2]["Performance"] == 1
assert integer(before_serialization[-1]["Outputs"]["combined"]) == 37

unknown = enter_case("disconnect-after-entry", scenario, inputs, DRIVE, "assign:tens", "disconnect")
assert unknown[0]["Kind"] == "started"
assert verdict(unknown, "disconnect-after-entry", scenario) == "executionError"

broken = dict(RunID="closed-observation-pipe", Scenario=scenario, Source=DRIVE, Inputs=inputs, PauseOn="started")
with (ROOT / "closed-observation-pipe.stderr.log").open("w") as stderr, subprocess.Popen(
    [BINARY, "-test.run", "^TestUC08ProbeProcess$"],
    env=dict(os.environ, OPENSYSML_UC08_EXPERIMENT="1"),
    stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=stderr, text=True, cwd=ROOT,
) as process:
    try:
        process.stdin.write(json.dumps(broken) + "\n")
        process.stdin.flush()
        actual = json.loads(process.stdout.readline())
        assert actual["Kind"] == "started"
        (ROOT / "closed-observation-pipe.jsonl").write_text(json.dumps(actual) + "\n")
        process.stdout.close()
        process.stdin.write('"continue"\n')
        process.stdin.flush()
        status = process.wait(timeout=5)
        assert status != 0
        print(f"Closed observation pipe child exit: {status}")
        assert verdict([actual], broken["RunID"], scenario) == "executionError"
    finally:
        if process.poll() is None:
            process.kill()

nested_name = "ProbeNested::Drive"
nested = enter_case("duplicate-names", nested_name, {}, NESTED)
assert verdict(nested, "duplicate-names", nested_name) == "completed"
nested_actions = steps(nested, {"shared"})
assert len(nested_actions) == 2 and nested_actions[0]["Performance"] != nested_actions[1]["Performance"]
source_step(nested, NESTED, "ProbeLeft::Branch::shared")
source_step(nested, NESTED, "ProbeRight::Branch::shared")
assert sorted(f["Scenario"] for f in nested if f["Kind"] == "wait") == ["ProbeLeft::Branch", "ProbeRight::Branch"]
assert all(f["Sequence"] < nested_actions[0]["Sequence"] for f in nested if f["Kind"] == "wait")
anonymous = steps(nested, {"usage_action"})
assert len(anonymous) == 2 and anonymous[0]["Node"] != anonymous[1]["Node"]
assert all(f["Document"] == "fixture.sysml" and NESTED[f["Offset"]:f["Offset"] + f["Length"]].startswith("accept after") for f in anonymous)
assert [(f["Scenario"], integer(f["Value"])) for f in nested if f["Kind"] == "assign"] == [
    ("ProbeRight::Branch", 22), ("ProbeLeft::Branch", 11),
]

state_name = "ProbeState::Drive"
state = enter_case("state-dispatch", state_name, {}, STATE)
assert verdict(state, "state-dispatch", state_name) == "completed"
order = [f["Kind"] for f in state if f["Kind"] in {"send", "accept", "exit", "transition"}]
assert order == ["send", "accept", "exit", "transition"], order

before = enter_case("cancel-before-dispatch", state_name, {}, STATE, "send")
assert verdict(before, "cancel-before-dispatch", state_name) == "interrupted"
assert not any(f["Kind"] in {"accept", "transition"} for f in before)
after = enter_case("cancel-after-dispatch", state_name, {}, STATE, "transition")
assert verdict(after, "cancel-after-dispatch", state_name) == "completed"
assert [f["Kind"] for f in after if f["Kind"] in {"send", "accept", "exit", "transition"}] == order

for damaged in (complete[1:], complete[:2] + complete[3:], complete[:3] + complete[2:], complete[:1] + complete[2:3] + complete[1:2] + complete[3:]):
    assert verdict(damaged, "definition", scenario) == "executionError"

print("Live native controls passed: typed definition and usage, instant action, repeated values, refusal,")
print("two confirmed interruption points, completion before cancellation, ambiguous disconnect, canonical duplicate")
print("action names, committed state dispatch order, and rejected missing, duplicated and reordered frames.")

if hasattr(faulthandler, "cancel_dump_traceback_later"):
    faulthandler.cancel_dump_traceback_later()
