#!/usr/bin/env python3
"""Check the private provider over its real stdin and stdout pipes."""

import hashlib
import itertools
import json
import os
from pathlib import Path
import queue
import subprocess
import sys
import threading

DRIVE = """package ScenarioExecutionFixture {
    private import ScalarValues::Integer;
    action def Drive {
        in attribute left : Integer;
        in attribute right : Integer;
        attribute tens : Integer;
        out attribute combined : Integer;
        first start;
        then action readFirst { assign tens := left * 10; }
        then action combine { assign combined := tens + right; }
        then done;
    }
}
"""

REPETITIONS = """package Repetitions {
    private import ScalarValues::Integer;
    action def Run {
        in attribute values : Integer[1..*] ordered nonunique;
        in attribute factor : Integer default 10;
        out attribute result : Integer;
        first start;
        then action calculate { assign result := values#(1) * factor + values#(2); }
        then done;
    }
}
"""

STOP = """package Stop {
    private import ScalarValues::Integer;
    action def Run {
        attribute retained : Integer;
        first start;
        then action record { assign retained := 19; }
        then action work { loop action { assign retained := 19; } until false; }
        then done;
    }
}
"""

STATE = """package ProbeState {
    private import ScalarValues::Integer;
    attribute def Ping;
    part def Worker {
        attribute hits : Integer = 0;
        state Gate {
            entry; then idle;
            state idle;
            state accepted {
                entry action { assign hits := hits + 1; }
            }
            transition first idle accept Ping then accepted;
        }
    }
    action def Drive {
        action create { out result : Worker = new Worker(); }
        action launch { in worker : Worker; perform worker.Gate.start; }
        action notify { in worker : Worker; send new Ping() to worker; }
        flow create.result to launch.worker;
        flow create.result to notify.worker;
        first start then create;
        first create then launch;
        first launch then notify;
        first notify then done;
    }
}
"""

REPEATED_ENTRY = """// The first byte span follows decoded UTF-8: é
package RepeatedEntry {
    private import ScalarValues::Integer;
    action def Run {
        out attribute c : Integer = 0;
        first start then worker;
        action worker {
            attribute i : Integer = 0;
            while i < 1 {
                first start then a;
                action a[2] { assign c := c + 1; }
                succession first [*] a then [1] bump;
                action bump { assign i := i + 1; }
            }
        }
        then done;
    }
}
"""

ENTRY = "model/fixture.sysml"
TIMEOUT = 30
CASES = itertools.count(1)


def wire(obj):
    return json.dumps(obj, separators=(",", ":"), ensure_ascii=False).encode()


def request(source, scenario, inputs):
    sources = [{"path": ENTRY, "contents": source}]
    return {
        "kind": "launch",
        "binding": {
            "exchange": {"invocationId": "invocation", "requestId": "request"},
            "preparedBindingId": "binding",
            "modelDigest": hashlib.sha256(wire(sources)).hexdigest(),
            "scenario": scenario,
        },
        "selection": {"scope": {"projectId": "project", "snapshotId": "snapshot"}, "modelEntry": ENTRY},
        "sources": sources,
        "inputs": inputs,
    }


def integer(feature, n):
    return {"feature": feature, "declaredType": "ScalarValues::Integer", "value": {"intValue": str(n)}}


def save_evidence(commands, stdout, status, stderr):
    if evidence_dir := os.getenv("SYSENG_UC08_NATIVE_EVIDENCE_DIR"):
        directory = Path(evidence_dir)
        directory.mkdir(parents=True, exist_ok=True)
        prefix = directory / f"{next(CASES):02d}"
        prefix.with_suffix(".launch.jsonl").write_bytes(b"".join(commands))
        prefix.with_suffix(".stdout.jsonl").write_bytes(b"".join(stdout))
        prefix.with_suffix(".stderr.log").write_bytes(stderr)
        prefix.with_suffix(".status").write_text(f"{status}\n")


def run(binary, launch, cancel_at=None, cancellation=None, pre_cancel=False, kill=False):
    binding = launch["binding"]
    commands = [wire(launch) + b"\n"]
    env = dict(os.environ, OPENSYSML_LIBRARY_PATH="/absent-uc08-test-library",
               OPENSYSML_TOOLS="/absent-uc08-test-tools", OPENSYSML_ENGINES="/absent-uc08-test-engines")
    with subprocess.Popen([binary], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                          stderr=subprocess.PIPE, env=env) as child:
        pending = queue.Queue()

        def read_stdout():
            for line in child.stdout:
                pending.put(line)
            pending.put(None)

        threading.Thread(target=read_stdout, daemon=True).start()
        cancel = {"kind": "cancel", "binding": binding}
        try:
            child.stdin.write(commands[0])
            if pre_cancel:
                commands.append(wire(cancellation or cancel) + b"\n")
                child.stdin.write(commands[-1])
            child.stdin.flush()
            if pre_cancel or cancel_at is None:
                child.stdin.close()

            frames, raw = [], []
            sent_cancel = False
            while (line := pending.get(timeout=TIMEOUT)) is not None:
                assert line.endswith(b"\n"), line
                raw.append(line)
                frame = json.loads(line)
                frames.append(frame)
                assert frame["sequence"] == len(frames), frames
                assert frame["binding"] == binding, frames
                if cancel_at is not None and not sent_cancel and cancel_at(frame):
                    if kill:
                        child.kill()
                    else:
                        commands.append(wire(cancellation or cancel) + b"\n")
                        child.stdin.write(commands[-1])
                    child.stdin.close()
                    sent_cancel = True
            status = child.wait(timeout=TIMEOUT)
            stderr = child.stderr.read()
        finally:
            if child.poll() is None:
                child.kill()
    save_evidence(commands, raw, status, stderr)
    return frames, status, stderr.decode()


def receipt(record, kind):
    frames, status, stderr = record
    assert status == 0, (frames, status, stderr)
    assert frames[-1]["kind"] == kind, (frames, stderr)
    if kind == "notStarted":
        assert len(frames) == 1 and frames[0]["reason"], frames
        return []
    assert frames[0]["kind"] == "admitted", frames
    assert all(frame["kind"] == "observed" for frame in frames[1:-1]), frames
    if kind == "interrupted":
        assert frames[-1]["reason"], frames
    return [frame["observation"] for frame in frames[1:-1]]


def main(binary):
    launch = request(DRIVE, "ScenarioExecutionFixture::Drive", [integer("left", 3), integer("right", 7)])
    obs = receipt(run(binary, launch), "completed")
    bodies = [item for item in obs if item["kind"] == "actionEntry"]
    assert [item["element"] for item in bodies] == [
        "ScenarioExecutionFixture::Drive::readFirst", "ScenarioExecutionFixture::Drive::combine",
    ], obs
    assert bodies[0]["performance"] != bodies[1]["performance"], obs
    assert [(item["kind"], item["element"], item["value"]) for item in obs if "value" in item] == [
        ("assignment", "ScenarioExecutionFixture::Drive::tens", {"intValue": "30"}),
        ("assignment", "ScenarioExecutionFixture::Drive::combined", {"intValue": "37"}),
        ("output", "ScenarioExecutionFixture::Drive::combined", {"intValue": "37"}),
    ], obs
    usage = DRIVE.rstrip()[:-1] + "    action Selected : Drive;\n}\n"
    obs = receipt(run(binary, request(usage, "ScenarioExecutionFixture::Selected", launch["inputs"])), "completed")
    assert any(item.get("value") == {"intValue": "37"} for item in obs if item["kind"] == "output"), obs
    sibling_launch = {**launch, "binding": dict(launch["binding"])}
    sibling_launch["sources"] = [
        {"path": ENTRY, "contents": "package Entry { private import ScenarioExecutionFixture::*; }"},
        {"path": "model/sibling.sysml", "contents": DRIVE},
    ]
    sibling_launch["binding"]["modelDigest"] = hashlib.sha256(wire(sibling_launch["sources"])).hexdigest()
    obs = receipt(run(binary, sibling_launch), "completed")
    assert any(item.get("value") == {"intValue": "37"} for item in obs if item["kind"] == "output"), obs
    print("Definition and usage entry, a sibling scenario, stable performances and typed values observed.")

    repeats = request(REPETITIONS, "Repetitions::Run", [
        {"feature": "values", "declaredType": "ScalarValues::Integer",
         "value": {"sequence": {"elements": [{"intValue": "3"}, {"intValue": "3"}]}}},
        integer("values", 7),
    ])
    obs = receipt(run(binary, repeats), "completed")
    assert [item["value"] for item in obs if item["kind"] == "output"] == [{"intValue": "33"}], obs
    print("Typed sequence and repeated flat inputs retain order, repetitions and native default.")

    receipt(run(binary, request(DRIVE, "ScenarioExecutionFixture::Missing", launch["inputs"])), "notStarted")
    receipt(run(binary, request(DRIVE, "ScenarioExecutionFixture::Drive", [integer("left", 3)])), "notStarted")
    receipt(run(binary, launch, pre_cancel=True), "notStarted")
    corrupt = {**launch, "sources": [{"path": ENTRY, "contents": DRIVE + " "}]}
    frames, status, stderr = run(binary, corrupt)
    assert status != 0 and not frames and "digest" in stderr, (frames, stderr)
    mismatch = {"kind": "cancel", "binding": {**launch["binding"], "preparedBindingId": "different"}}
    frames, status, stderr = run(binary, launch, cancellation=mismatch, pre_cancel=True)
    assert status != 0 and not frames and "invalid cancel" in stderr, (frames, stderr)
    print("Refusal and pre-entry cancel establish no start. Changed source and foreign cancel fail closed.")

    busy = request(STOP, "Stop::Run", [])
    obs = receipt(run(binary, busy, cancel_at=lambda f: f.get("observation", {}).get("kind") == "assignment"), "interrupted")
    assert obs[:2] == [
        {"kind": "actionEntry", "element": "Stop::Run::record", "performance": "2"},
        {"kind": "assignment", "element": "Stop::Run::retained", "performance": "2", "value": {"intValue": "19"}},
    ], obs[:8]
    fault = DRIVE.replace("out attribute combined : Integer;", "out attribute combined : ScalarValues::Real;")
    fault = fault.replace("assign combined := tens + right;", "assign combined := tens / right;")
    broken = request(fault, "ScenarioExecutionFixture::Drive", [integer("left", 3), integer("right", 0)])
    obs = receipt(run(binary, broken), "interrupted")
    assert any(item.get("value") == {"intValue": "30"} for item in obs if item["kind"] == "assignment"), obs
    frames, status, _ = run(binary, busy, cancel_at=lambda f: f.get("observation", {}).get("kind") == "assignment", kill=True)
    assert status != 0 and frames[0]["kind"] == "admitted", (status, frames[:4])
    assert all(frame["kind"] == "observed" for frame in frames[1:]), frames[-4:]
    print("Cooperative and native runtime stops preserve the actual assignment prefix. Forced termination produced no terminal receipt.")

    obs = receipt(run(binary, request(STATE, "ProbeState::Drive", [])), "completed")
    transitions = [item for item in obs if item["kind"] == "stateTransition"]
    assert any(item["sourceState"].endswith("::idle") and item["targetState"].endswith("::accepted") for item in transitions), obs
    for kind in ("stateEnter", "stateExit", "send", "accept", "assignment"):
        assert any(item["kind"] == kind for item in obs), (kind, obs)
    dispatch = [item["kind"] for item in obs]
    assert dispatch.index("send") < dispatch.index("accept") < dispatch.index("stateExit"), obs
    invalid_move = STATE.replace("hits : Integer", "hits : ScalarValues::Real").replace("hits + 1", "hits / hits")
    obs = receipt(run(binary, request(invalid_move, "ProbeState::Drive", [])), "interrupted")
    assert any(item["kind"] == "stateEnter" and item["element"].endswith("::idle") for item in obs), obs
    assert not any(item["kind"] == "stateTransition" and item["sourceState"].endswith("::idle") for item in obs), obs
    print("Actual native dispatch records endpoints and events, and excludes the failed transition.")

    with subprocess.Popen([binary], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE) as child:
        child.stdout.close()
        child.stdin.write(wire(launch) + b"\n")
        child.stdin.close()
        status = child.wait(timeout=TIMEOUT)
        stderr = child.stderr.read()
        assert status != 0, (status, stderr)
    save_evidence([wire(launch) + b"\n"], [], status, stderr)
    print("The child stopped when its native admission frame could not be written.")

    obs = receipt(run(binary, request(REPEATED_ENTRY, "RepeatedEntry::Run", [])), "completed")
    repeated = [item for item in obs if item["kind"] == "actionEntry" and item["element"].endswith(("::a", "#a"))]
    assert len(repeated) == 2 and repeated[0]["element"] == repeated[1]["element"], obs
    assert repeated[0]["performance"] != repeated[1]["performance"], obs
    block = next(item for item in obs if item["kind"] == "actionEntry" and "#*" in item["element"])
    source_span, _, _ = block["element"].partition("#")
    model_path, offset, length = source_span.rsplit(":", 2)
    assert model_path == ENTRY and REPEATED_ENTRY.encode()[int(offset):int(offset) + int(length)].startswith(b"while i < 1"), obs
    print("Repeated native body entry retains one canonical element, distinct performances and its exact UTF-8 source span.")

if __name__ == "__main__":
    main(str(Path(sys.argv[1]).resolve(strict=True)))
