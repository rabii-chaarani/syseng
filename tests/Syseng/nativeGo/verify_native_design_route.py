#!/usr/bin/env python3
"""Exercise the actual Darwin MCP host's UC01 route and UC05 compatibility."""
import argparse
import json
import os
import selectors
import subprocess
import tempfile
import time
from pathlib import Path

from verify_native_go import ENTRY, TOOL, make_snapshots, native_config

DESIGN = "syseng_design"
QUESTION = {"outcome": "question", "reason": "required needs information is missing"}
PROBLEM = {"problemInput": {"text": "Design a passive airflow monitor."}}


class NativeClient:
    def __init__(self, process):
        self.process = process
        self.selector = selectors.DefaultSelector()
        self.selector.register(process.stdout, selectors.EVENT_READ)
        self.pending = b""
        self.sequence = 0

    def send(self, method, params):
        self.process.stdin.write(json.dumps({"jsonrpc": "2.0", "method": method, "params": params}).encode() + b"\n")
        self.process.stdin.flush()

    def request(self, method, params):
        self.sequence += 1
        request = {"jsonrpc": "2.0", "id": self.sequence, "method": method, "params": params}
        self.process.stdin.write(json.dumps(request).encode() + b"\n")
        self.process.stdin.flush()
        deadline = time.monotonic() + 45
        while time.monotonic() < deadline:
            if b"\n" not in self.pending:
                if not self.selector.select(max(0, deadline - time.monotonic())):
                    break
                chunk = os.read(self.process.stdout.fileno(), 65536)
                if not chunk:
                    raise AssertionError(f"native host exited while handling {method}")
                self.pending += chunk
                continue
            line, self.pending = self.pending.split(b"\n", 1)
            message = json.loads(line)
            if message.get("id") == self.sequence:
                print(json.dumps({"method": method, "response": message}), flush=True)
                return message
        raise AssertionError(f"native host timed out while handling {method}")

    def initialize(self):
        reply = self.request("initialize", {"protocolVersion": "2025-11-25", "capabilities": {},
                                           "clientInfo": {"name": "uc01-native-acceptance", "version": "1"}})
        assert reply.get("result", {}).get("protocolVersion") == "2025-11-25", reply
        self.send("notifications/initialized", {})
        reply = self.request("tools/list", {})
        return {tool["name"]: tool for tool in reply["result"]["tools"]}

    def call(self, name, arguments):
        return self.request("tools/call", {"name": name, "arguments": arguments})

    def close(self):
        self.selector.close()
        self.process.stdin.close()
        try:
            status = self.process.wait(timeout=15)
        except subprocess.TimeoutExpired:
            self.process.terminate()
            status = self.process.wait(timeout=10)
        assert status == 0, f"native host exited {status}"


def run_case(root, args, enabled, allow_design=False, verify=None):
    root.mkdir(mode=0o700)
    _, snapshots = make_snapshots(root, args.git)
    config = native_config(root, args, snapshots)
    if allow_design:
        config["Policies"].append({**config["Policies"][0], "Operation": DESIGN,
                                  "RequiredTool": DESIGN, "Workflow": "NativeDesign", "Step": "Design",
                                  "RequiredStep": "Design"})
    path = root / "native.json"
    path.write_text(json.dumps(config))
    env = os.environ.copy()
    if enabled:
        env["SYSENG_ENABLE_NATIVE_DESIGN"] = "1"
    else:
        env.pop("SYSENG_ENABLE_NATIVE_DESIGN", None)
    with (args.evidence / f"{root.name}-host.log").open("wb") as log:
        child = subprocess.Popen([str(args.syseng), "host", "-config", str(path)], env=env,
                                 stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=log)
        client = NativeClient(child)
        try:
            tools = client.initialize()
            return verify(client, tools)
        finally:
            client.close()


def assert_no_reply(frame):
    assert frame.get("error") or frame.get("result", {}).get("isError"), frame
    assert not frame.get("result", {}).get("structuredContent"), frame


def disabled_case(client, tools):
    assert TOOL in tools and DESIGN not in tools, tools.keys()
    assert_no_reply(client.call(DESIGN, PROBLEM))
    source = client.call(TOOL, {"model": {"snapshotKey": "and", "modelEntry": ENTRY}, "targetLanguage": "Go"})
    result = source.get("result", {})
    assert not result.get("isError") and result.get("structuredContent", {}).get("files"), source


def discovery_case(client, tools):
    assert TOOL in tools, tools.keys()
    if DESIGN not in tools:
        refusal = client.call(DESIGN, PROBLEM)
        raise AssertionError(f"enabled native host does not expose the approved DesignCall route: {refusal}")
    assert set(tools[DESIGN]["inputSchema"]["properties"]) == {"problemInput", "needsInput", "draft", "simulation"}


def denied_case(client, _tools):
    assert_no_reply(client.call(DESIGN, PROBLEM))


def enabled_case(client, _tools):
    assert_no_reply(client.call(DESIGN, {"problemInput": {"text": 1}}))
    assert_no_reply(client.call(DESIGN, {**PROBLEM, "draft": {"stageName": "Behaviour",
        "baseRevision": "candidate", "files": [{"path": "model/draft.sysml", "contents": "package Draft {}"}]}}))
    result = client.call(DESIGN, PROBLEM)["result"]
    assert not result.get("isError"), result
    assert result.get("structuredContent") == QUESTION, result
    assert len(result["content"]) == 1 and result["content"][0]["type"] == "text", result
    assert json.loads(result["content"][0]["text"]) == QUESTION, result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for opt in ("syseng", "go", "git", "sysml", "evidence"):
        parser.add_argument(f"--{opt}", type=Path, required=True)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="u1r-", dir="/private/tmp") as scratch:
        root = Path(scratch)
        run_case(root / "off", args, False, verify=disabled_case)
        run_case(root / "discovery", args, True, verify=discovery_case)
        run_case(root / "denied", args, True, verify=denied_case)
        run_case(root / "allowed", args, True, allow_design=True, verify=enabled_case)
    print("Native governed UC01 route acceptance passed.", flush=True)


if __name__ == "__main__":
    main()
