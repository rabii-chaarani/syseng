#!/usr/bin/env python3
"""Verify independent native UC01 admission and governed no-effect evidence."""
import argparse
import hashlib
import json
import os
import sqlite3
import subprocess
import tempfile
from pathlib import Path

from verify_native_design_route import DESIGN, PROBLEM, NativeClient, assert_no_reply, disabled_case, run_case
from verify_native_go import make_snapshots, native_config


def records(path):
    with sqlite3.connect(path.as_uri() + "?mode=ro", uri=True) as db:
        tables = db.execute("SELECT name FROM sqlite_schema WHERE type = 'table' ORDER BY name").fetchall()
        return {name: sorted(db.execute('SELECT * FROM "' + name.replace('"', '""') + '"').fetchall(), key=repr)
                for (name,) in tables}


def host_events(path):
    return [json.loads(line) for line in path.read_text().splitlines() if line.startswith("{")]


def expected_fingerprint():
    canonical = b'{"problemInput":{"text":"Design a passive airflow monitor.","supportingMaterialReferences":[]}}'
    return hashlib.sha256(DESIGN.encode() + b"\0" + canonical).hexdigest()


def verify_events(events, permitted):
    roles = {entry["sysengNativeRole"]: entry["peerPid"] for entry in events if "sysengNativeRole" in entry}
    assert "host" in roles and "adapter" in roles and roles["host"] != roles["adapter"], roles
    owner = [entry for entry in events if "sysengNativeDesign" in entry]
    observations = [entry["sysengObservation"] for entry in events if "sysengObservation" in entry]
    assert len(observations) == 1 and json.loads(observations[0]["attemptId"])[1] == "3", observations
    writes = [entry for entry in events if "sysengNativeWrite" in entry]
    if not permitted:
        assert not owner and not writes and observations[0]["decision"] != "passed", events
        assert not observations[0]["effectOutcomes"], observations
        return
    assert len(owner) == len(writes) == 1, events
    item = owner[0]
    assert item["initialState"] == "awaitingSubmission" and item["finalState"] == "inputRequired", item
    assert item["operation"] == DESIGN and item["fingerprint"] == expected_fingerprint(), item
    assert (item["principal"], item["project"], item["role"]) == ("native-agent", "native-source", "agent"), item
    assert item["invocationId"] and item["invocationId"] == writes[0]["invocationId"], writes
    assert item["attemptId"] == writes[0]["attemptId"] == observations[0]["attemptId"], events
    assert writes[0]["sysengNativeWrite"] == "confirmed", writes
    assert observations[0]["effectOutcomes"] == ["effect produced"], observations


def run(args, root, permitted):
    root.mkdir(mode=0o700)
    _, snapshots = make_snapshots(root, args.git)
    config = native_config(root, args, snapshots)
    config["Policies"].append({**config["Policies"][0], "Operation": DESIGN,
        "RequiredTool": DESIGN, "Workflow": "NativeDesign", "Step": "Design", "RequiredStep": "Design",
        "StepPermits": permitted})
    file = root / "native.json"
    file.write_text(json.dumps(config))
    env = {**os.environ, "SYSENG_ENABLE_NATIVE_DESIGN": "1"}
    event_file = args.evidence / f"{root.name}-effects.log"
    with event_file.open("wb") as log:
        process = subprocess.Popen([str(args.syseng), "host", "-config", str(file)], env=env,
                                   stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=log)
        client = NativeClient(process)
        try:
            assert DESIGN in client.initialize()
            before = records(Path(config["RecordsPath"]))
            reply = client.call(DESIGN, PROBLEM)
            if permitted:
                assert reply["result"]["structuredContent"]["outcome"] == "question", reply
            else:
                assert_no_reply(reply)
            assert records(Path(config["RecordsPath"])) == before, "governed Records changed"
        finally:
            client.close()
    verify_events(host_events(event_file), permitted)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for opt in ("syseng", "go", "git", "sysml", "evidence"):
        parser.add_argument(f"--{opt}", type=Path, required=True)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="u1e-", dir="/private/tmp") as scratch:
        run_case(Path(scratch) / "off-mixed-config", args, False, allow_design=True, verify=disabled_case)
        for permitted in (False, True):
            run(args, Path(scratch) / ("allow" if permitted else "deny"), permitted)
    print("Native UC01 owner, policy, reply, and independent Records controls passed.")


if __name__ == "__main__":
    main()
