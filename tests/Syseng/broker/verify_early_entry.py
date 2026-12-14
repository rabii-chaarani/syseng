"""VC-UC01-09 readiness only. The independent worker is not a broker launch."""
import hashlib
import json
import os
from pathlib import Path
import re
import selectors
import shutil
import subprocess
import sys
import tempfile
import time

TOOL = Path("/opt/homebrew/bin/sysml")
FIXTURE = Path(__file__).parent / "testdata/early"
SCENARIO = "UC01ProbeEntry::Quick"
FILES = ["Decoy.sysml", "Entry.sysml", "Logic.sysml"]
TOOL_SHA = "fd1619dd5f68586709e543d39d1f6cd7bbfcfdd6d38f1169325acf07e9d380fe"
GRAPH_SHA = "f90a7834a75ef1cc699be5db6e8184b9c99ec9ffbec8d433a2e437c4878797a4"


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def manifest(root):
    return {p.name: digest(p.read_bytes()) for p in root.iterdir()}


def fingerprint(root):
    source = [{"path": "Entry.sysml", "contents": (root / "Entry.sysml").read_text()}]
    return digest(json.dumps(source, separators=(",", ":")).encode())


def expect(condition, message):
    if not condition:
        raise ValueError(message)


def entry(root, scenario, output):
    graph = subprocess.check_output([TOOL, "-no-record-cache", "-graphs", scenario, *FILES],
                                    cwd=root, timeout=10)
    parsed = json.loads(graph)
    expect(parsed["subject"] == scenario and parsed["actions"][0]["scope"] == scenario, "wrong graph")
    raw = bytearray()
    with subprocess.Popen([TOOL, "-no-record-cache", *FILES], cwd=root, stdin=subprocess.PIPE,
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT, bufsize=0) as worker:
        try:
            with selectors.DefaultSelector() as reader:
                reader.register(worker.stdout, selectors.EVENT_READ)
                run_steps(worker, reader, raw, scenario)
            tail, _ = worker.communicate(timeout=8)
            raw.extend(tail)
        finally:
            if worker.poll() is None:
                worker.kill()
                worker.wait()
            output.write_bytes(raw)
    expect(worker.returncode == 0 and raw.count(b"token 1@beginFixture") == 1, "missing or duplicate entry")
    expect(raw.index(b"token 1@beginFixture") < raw.index(b"token 1@finishFixture")
           < raw.index(b"Final state: Completed"), "wrong entry order")
    observed = re.findall(rb"^    observed = (\d+)$", raw, re.M)
    expect(len(observed) == 1, "missing unique result")
    return dict(pid=worker.pid, scenario=scenario, graph=digest(graph), trace=digest(raw),
                fingerprint=fingerprint(root), files=manifest(root), result=int(observed[0]))


def run_steps(worker, reader, raw, scenario):
    def step(command, token):
        offset = len(raw)
        if command:
            worker.stdin.write((command + "\n").encode())
        deadline = time.monotonic() + 8
        while token not in raw[offset:]:
            expect(reader.select(max(0, deadline - time.monotonic())), "missing " + repr(token))
            chunk = os.read(worker.stdout.fileno(), 4096)
            expect(chunk, "premature simulator exit")
            raw.extend(chunk)
        expect(worker.poll() is None, "worker no longer live")

    step("", b"SysML v2 REPL")
    step("%trace on", b"trace: on")
    step("%action " + scenario, f'Started action executor for "{scenario}"'.encode())
    expect(b"token 1@beginFixture" not in raw, "entry before continue")
    step("%continue", b"token 1@beginFixture")
    worker.stdin.write(b"%exit\n")


def qualify(profile, evidence):
    expect(digest(TOOL.read_bytes()) == TOOL_SHA, "unreviewed simulator")
    expected = manifest(FIXTURE)
    expect(expected == {
        "Entry.sysml": "03cdbbef1b87161c4114a7ee2c4b0fa70882db0106e4bb418e6b3b9338f2275f",
        "Decoy.sysml": "f1cf336cc9e3f0746b821d976f522bc1357b4ed0c4a4e103c9203d8986f20d38",
        "Logic.sysml": "f282161ec0765e4e9ddc17199d9db782c1f269497f599cdebc782d6ec69f5b29",
    }, "fixture differs from the reviewed R2 closure")
    selected = fingerprint(FIXTURE)
    match = re.findall(r"admitted operation=simulate-early .*AttemptId:([a-f0-9]+) .*Fingerprint:" +
                       selected + r"} ScenarioId:" + SCENARIO + r"}", profile.read_text())
    expect(len(match) == 1, "unmatched protected invocation")
    checks = {}
    for label, scenario in (("selected", SCENARIO), ("decoy", "UC01ProbeDecoy::Quick"), ("prior", SCENARIO)):
        with tempfile.TemporaryDirectory() as scratch:
            root = shutil.copytree(FIXTURE, Path(scratch) / "model")
            if label == "prior":
                path = root / "Entry.sysml"
                path.write_text(path.read_text().replace("cycles = 3", "cycles = 2"))
            before = manifest(root)
            result = entry(root, scenario, evidence / (label + ".trace"))
            expect(result["files"] == before, "changed worker closure")
            checks[label] = result
    for label, result in checks.items():
        matches = (result["files"] == expected and result["fingerprint"] == selected
                   and result["scenario"] == SCENARIO and result["graph"] == GRAPH_SHA)
        expect(matches == (label == "selected"), "incorrect attribution: " + label)
        expect(result["result"] == {"selected": 3, "decoy": 8, "prior": 2}[label], "wrong result")
    expect(digest(TOOL.read_bytes()) == TOOL_SHA, "changed simulator")
    return dict(invocation=match[0], ingress=digest(profile.read_bytes()), tool=TOOL_SHA,
                independent_readiness_controls=checks)


if __name__ == "__main__":
    destination = Path(sys.argv[2])
    destination.mkdir()
    print(json.dumps(qualify(Path(sys.argv[1]), destination), indent=2))
