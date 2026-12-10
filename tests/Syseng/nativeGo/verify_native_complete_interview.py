#!/usr/bin/env python3
"""Exercise the actual complete UC01 interview without creating project state."""

import argparse
import hashlib
import json
import sqlite3
import tempfile
from pathlib import Path

from verify_native_design_route import DESIGN, PROBLEM, QUESTION, assert_no_reply, disabled_case, run_case
from verify_native_go import ENTRY, TOOL


ANSWERS = {
    "problemContext": "Monitor passive airflow at a facility.",
    "affectedStakeholders": ["facility operator"],
    "desiredOutcomes": ["Detect inadequate flow"],
    "rationale": ["Reduce undetected interruption"],
    "examples": [],
    "signsOfSuccess": [],
    "knownConstraints": [],
    "openQuestions": [],
}
INTERVIEW = {
    "problemInput": {**PROBLEM["problemInput"], "supportingMaterialReferences": []},
    "needsInput": ANSWERS,
}
AWAITING_STAGE = {"outcome": "question", "reason": "the next selected stage is awaiting its inputs"}


def records(root):
    path = root / "records.sqlite"
    with sqlite3.connect(f"{path.as_uri()}?mode=ro", uri=True) as db:
        return db.execute(
            "SELECT project_id, principal_id, role, record_type, record_key, payload "
            "FROM project_records ORDER BY project_id, principal_id, role, record_type, record_key"
        ).fetchall()


def question(frame, expected):
    result = frame.get("result", {})
    assert not result.get("isError") and result.get("structuredContent") == expected, frame
    block, = result["content"]
    assert block["type"] == "text" and json.loads(block["text"]) == expected, result


def owner_events(path):
    events = [json.loads(line) for line in path.read_text().splitlines() if '"sysengNativeDesign"' in line]
    return [event for event in events if event["sysengNativeDesign"] == "owner settled"]


def enabled_interview(client, tools, root):
    assert "needsInput" in tools[DESIGN]["inputSchema"]["properties"], tools
    source = client.call(TOOL, {"model": {"snapshotKey": "and", "modelEntry": ENTRY}, "targetLanguage": "Go"})
    assert source.get("result", {}).get("structuredContent", {}).get("files"), source
    question(client.call(DESIGN, PROBLEM), QUESTION)
    before = records(root)
    interview = client.call(DESIGN, INTERVIEW)
    assert records(root) == before, "complete interview changed project Records"
    question(interview, AWAITING_STAGE)
    malformed = {**INTERVIEW, "needsInput": {**ANSWERS, "unexpected": "not modeled"}}
    assert_no_reply(client.call(DESIGN, malformed))
    incomplete = {**INTERVIEW, "needsInput": {**ANSWERS, "rationale": []}}
    question(client.call(DESIGN, incomplete), QUESTION)
    assert records(root) == before, "interview controls changed project Records"


def verify_owner(path):
    expected = hashlib.sha256(DESIGN.encode() + b"\0" + json.dumps(INTERVIEW, separators=(",", ":")).encode()).hexdigest()
    events = owner_events(path)
    assert len(events) == 3, events
    matched, = [event for event in events if event["fingerprint"] == expected]
    assert matched["project"] == "native-source" and matched["principal"] == "native-agent" and matched["role"] == "agent", matched
    assert matched["attemptId"] and matched["invocationId"], matched
    assert matched["captureAction"] == "captureRequiredInformation" and matched["orderAction"] == "selectOrder", matched
    reports = [json.loads(line)["sysengObservation"] for line in path.read_text().splitlines() if '"sysengObservation"' in line]
    report, = [event for event in reports if event["attemptId"] == matched["attemptId"]]
    assert report["decision"] == "passed" and report["effectOutcomes"] == ["effect produced"], report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for flag in ("syseng", "go", "git", "sysml", "evidence"):
        parser.add_argument(f"--{flag}", type=Path, required=True)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="uc01-interview-", dir="/private/tmp") as scratch:
        base = Path(scratch)
        denied = base / "denied"
        def denied_interview(client, _tools):
            before = records(denied)
            assert_no_reply(client.call(DESIGN, INTERVIEW))
            assert records(denied) == before, "policy refusal changed project Records"

        run_case(base / "off", args, False, verify=disabled_case)
        run_case(denied, args, True, verify=denied_interview)
        assert not owner_events(args.evidence / "denied-host.log"), "denied interview reached Design Control"
        allowed = base / "allowed"
        run_case(allowed, args, True, allow_design=True, verify=lambda client, tools: enabled_interview(client, tools, allowed))
        verify_owner(args.evidence / "allowed-host.log")
    print("Authenticated complete native interview reached Design Control without changing project Records.")


if __name__ == "__main__":
    main()
