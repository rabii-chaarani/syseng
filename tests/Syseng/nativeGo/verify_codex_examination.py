"""Exercise the deployed UC14 tools through a clean local Codex session."""
import argparse
import json
import os
from pathlib import Path
import selectors
import subprocess
import tempfile
import time

EXAMINE = "syseng_examine_codebase"
VALIDATE = "syseng_validate_drafts"


def exchange(process, method, params, number=None):
    frame = {"method": method, "params": params}
    if number is not None:
        frame["id"] = number
    process.stdin.write((json.dumps(frame) + "\n").encode())
    if number is None:
        return
    deadline = time.monotonic() + 90
    with selectors.DefaultSelector() as sel:
        sel.register(process.stdout, selectors.EVENT_READ)
        while time.monotonic() < deadline:
            if not sel.select(2):
                continue
            line = process.stdout.readline()
            if not line:
                raise RuntimeError("Codex closed during " + method)
            response = json.loads(line)
            if response.get("id") != number:
                continue
            if "error" in response:
                raise RuntimeError(response["error"])
            return response["result"]
    raise TimeoutError(method)


def session(args, home, run):
    env = dict(PATH=os.environ["PATH"], HOME=str(home), CODEX_HOME=str(home), TMPDIR="/private/tmp")
    with (home / "client.log").open("ab") as log:
        process = subprocess.Popen([args.codex, "app-server", "--listen", "stdio://"], cwd=home, env=env,
                                   stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=log, bufsize=0)
        try:
            exchange(process, "initialize", {"clientInfo": {"name": "syseng-pilot", "version": "1.0"},
                                            "capabilities": {"experimentalApi": True}}, 1)
            exchange(process, "initialized", {})
            thread = exchange(process, "thread/start", {"cwd": str(home), "ephemeral": True,
                               "approvalPolicy": "never", "sandbox": "read-only"}, 2)["thread"]["id"]
            servers = exchange(process, "mcpServerStatus/list", {"threadId": thread}, 3)
            server = next((s for s in servers["data"] if s["name"] == "syseng"), None)
            assert server, "SysEng did not start"
            tools = sorted(server["tools"])
            print("Codex discovered", tools, flush=True)
            assert EXAMINE in tools and VALIDATE in tools, "missing UC14 tools"

            def call(index, tool, arguments):
                result = exchange(process, "mcpServer/tool/call",
                                  dict(threadId=thread, server="syseng", tool=tool, arguments=arguments), index)
                assert not result.get("isError"), str(result)[:300]
                return result["structuredContent"]

            return run(call)
        finally:
            process.stdin.close()
            try:
                process.wait(timeout=10)
            except subprocess.TimeoutExpired:
                process.terminate()
                process.wait(timeout=10)


def verify(args, home):
    def examine(call):
        def request(pin, scope):
            return {"repository": {"snapshotKey": pin}, "scope": scope}

        for number, key, scope in [(4, "missing", args.scope), (5, args.commit, "outside")]:
            rejected = call(number, EXAMINE, request(key, scope))
            assert rejected["clarification"] and not rejected.get("examinationId"), rejected
        exam = call(6, EXAMINE, request(args.commit, args.scope))
        assert exam["snapshotId"] == args.commit and exam["scope"] == args.scope
        assert exam["citedEvidence"] and exam["gaps"], exam
        for citation in exam["citedEvidence"]:
            reference, claim = citation.split(" ", 1)
            pin, path, line = reference.split(":")
            assert pin == args.commit and path.startswith(args.scope + "/")
            body = subprocess.check_output(["/opt/homebrew/bin/git", "--no-replace-objects", "--no-lazy-fetch",
                                            "--git-dir", args.git_dir, "show", pin + ":" + path])
            assert claim.split()[-1].encode() in body.splitlines()[int(line) - 1], citation
        print("Scoped Git citations verified", len(exam["citedEvidence"]), flush=True)
        return exam["examinationId"]

    identity = session(args, home, examine)

    def validate(call):
        drafts = ["package Pilot { part p : MissingPilotType; }", "package Pilot { part def Command; }"]
        drafts.append(drafts[-1])
        missing = call(4, VALIDATE, {"examinationId": "missing", "drafts": drafts})
        assert not missing["receipts"] and missing["clarification"]
        result = call(5, VALIDATE, {"examinationId": identity, "drafts": drafts})
        rows = result["receipts"]
        assert [r["contents"] for r in rows] == drafts, result
        assert [r["status"] for r in rows] == ["failed", "passed", "passed"], result
        assert rows[0]["findings"], rows[0]
        print("After Codex restart", [r["status"] for r in rows])

    session(args, home, validate)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for field in ["codex", "binary", "config", "git-dir", "scope", "commit"]:
        parser.add_argument("--" + field, required=True)
    args = parser.parse_args()
    os.umask(0o077)
    with tempfile.TemporaryDirectory(dir="/private/tmp") as work:
        home = Path(work)
        (home / "config.toml").write_text(
            "[mcp_servers.syseng]\ncommand=" + json.dumps(args.binary) +
            "\nargs=" + json.dumps(["host", "-config", args.config]) +
            '\nstartup_timeout_sec=60\ntool_timeout_sec=90\n[mcp_servers.syseng.env]\n'
            'SYSENG_ENABLE_NATIVE_DESIGN="1"\nSYSENG_ENABLE_MACOS_WORKER="1"\n'
            'SYSENG_ENABLE_REVIEW_EVIDENCE="1"\nSYSENG_ENABLE_NATIVE_UC14="1"\n')
        verify(args, home)
