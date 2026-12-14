#!/usr/bin/env python3
"""Exercise the production Go route with an installed Codex and a loopback model."""
import argparse
import hashlib
import http.server
import json
import os
from pathlib import Path
import shlex
import subprocess
import threading
import time
import uuid


TOOL = "syseng_generate_source"
UNRELEASED_BACKENDS = ("Rust", "TypeScript", "JavaScript")
MODULE = "example.invalid/source-proof"
ENTRY = "model/client.sysml"
CLIENT = """package Client {
    private import ScalarValues::Boolean;
    private import Logic::Ready;
    calc def Use {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = Ready(left, right);
    }
}
"""
LOGIC = """package Logic {
    private import ScalarValues::Boolean;
    calc def Ready {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = EXPRESSION;
    }
}
"""
DECOY = LOGIC.replace("package Logic", "package Decoy").replace("EXPRESSION", "false")
CLIENT_GO = '''package client

import "example.invalid/source-proof/Logic"

func Use(left bool, right bool) bool {
	return logic.Ready(left, right)
}
'''
LOGIC_GO = """package logic

func Ready(left bool, right bool) bool {
	return left OPERATOR right
}
"""
TRUTH_TABLE = '''package main

import (
    "fmt"
    "example.invalid/source-proof/Client"
)

func main() {
    fmt.Println(client.Use(false,false), client.Use(false,true), client.Use(true,false), client.Use(true,true))
}
'''


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def git(exe, root, *args):
    return subprocess.check_output([str(exe), *args], cwd=root, text=True).strip()


def make_snapshots(root, git_binary):
    repo = root / "source"
    repo.mkdir()
    (repo / "model").mkdir()
    git(git_binary, repo, "init", "-q", "--initial-branch=main")
    git(git_binary, repo, "config", "user.name", "UC05 native verification")
    git(git_binary, repo, "config", "user.email", "uc05-native@example.invalid")
    (repo / "go.mod").write_text(f"module {MODULE}\n\ngo 1.27\n")
    (repo / ENTRY).write_text(CLIENT)
    (repo / "model/decoy.sysml").write_text(DECOY)
    logic = repo / "model/logic.sysml"
    snapshots = []
    for operator in ("and", "or"):
        logic.write_text(LOGIC.replace("EXPRESSION", f"left {operator} right"))
        git(git_binary, repo, "add", "--all")
        git(git_binary, repo, "commit", "-qm", f"committed {operator} fixture")
        snapshots.append({
            "ProjectID": "native-source", "SelectionKey": operator,
            "GitDir": str(repo / ".git"), "CommitID": git(git_binary, repo, "rev-parse", "HEAD"),
        })
    logic.write_text(LOGIC.replace("EXPRESSION", "false"))
    return repo, snapshots


class Fixture(http.server.BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_POST(self):
        if self.path != "/v1/responses" or self.headers.get("Authorization") != "Bearer local-fixture-key":
            self.send_error(403)
            return
        request = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        returned = any(item.get("type") in ("function_call_output", "mcp_call_output")
                       for item in request.get("input", []))
        catalog = request.get("tools", [])
        namespace = next((item["name"] for item in catalog
                          if any(child.get("name") == TOOL for child in item.get("tools", []))), None)
        name = TOOL if namespace else next((item.get("name", "") for item in catalog if TOOL in (item.get("name") or "")), None)
        self.server.discovery.append(name is not None)
        if returned or not self.server.case_keys:
            if "malformed" in self.server.case_keys:
                time.sleep(2.3)
            output = [{"type":"message","id":"fixture-message","role":"assistant","status":"completed",
                       "content":[{"type":"output_text","text":"Native source fixture finished","annotations":[]}]}]
        elif name is None:
            self.send_error(422, "UC05 source tool missing from discovery")
            return
        else:
            output = []
            for key in self.server.case_keys:
                if key in UNRELEASED_BACKENDS:
                    snapshot, language = "and", key
                else:
                    snapshot, language = ("and", "Python") if key == "unusable" else (key, "Go")
                entry = None if key == "malformed" else ENTRY
                arguments = {"model":{"modelEntry":entry,"snapshotKey":snapshot},"targetLanguage":language}
                item = {"type":"function_call","id":f"fixture-{key}","call_id":f"call-{key}",
                        "name":name,"arguments":json.dumps(arguments),"status":"completed"}
                if namespace:
                    item["namespace"] = namespace
                output.append(item)
        events = [{"type":"response.output_item.added","output_index":i,"item":item} for i,item in enumerate(output)]
        if output[0]["type"] == "message":
            events.append({"type":"response.output_text.delta","output_index":0,"content_index":0,
                           "item_id":"fixture-message","delta":"Native source fixture finished"})
        events.extend({"type":"response.output_item.done","output_index":i,"item":item} for i,item in enumerate(output))
        result = {"id":"fixture-response","object":"response","model":"gpt-5.4","status":"completed",
                  "output":output,"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}
        events.append({"type":"response.completed","response":result})
        stream = "".join("data: " + json.dumps(event) + "\n\n" for event in events).encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Content-Length", str(len(stream)))
        self.end_headers()
        self.wfile.write(stream)


def run_codex(case, codex, binary, configuration, keys):
    case.mkdir()
    for name in ("workspace", "logs", "db"):
        (case / name).mkdir()
    config = case / "native.json"
    config.write_text(json.dumps(configuration))
    wrapper = case / "mcp-server"
    words = [str(binary), "host", "-config", str(config)]
    launch = "exec " + shlex.join(words) + " 2>>" + shlex.quote(str(case / "host.stderr"))
    wrapper.write_text("#!/bin/sh\n" + launch + "\n")
    wrapper.chmod(0o700)

    codex_home = Path.home() / ".codex"
    identity = codex_home / "installation_id"
    assert not identity.is_symlink() and identity.is_file()
    identity_before = digest(identity)
    uuid.UUID(identity.read_text().strip())
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Fixture)
    server.case_keys, server.discovery = keys, []
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    port = server.server_port
    profile = case / "local-fixture.sb"
    quote = lambda path: json.dumps(str(path))
    repo = Path(__file__).resolve().parents[3]
    profile.write_text("\n".join([
        "(version 1)", "(allow default)",
        '(deny network-outbound (remote ip "*:*"))',
        f'(allow network-outbound (remote ip "localhost:{port}"))',
        f"(deny file-write* (subpath {quote(codex_home)}))",
        f"(deny file-read-data (subpath {quote(codex_home / 'skills')}))",
        f"(allow file-write* (literal {quote(identity)}))",
        f"(deny file-write* (subpath {quote(repo)}))",
        "",
    ]))
    overrides = {
        "model_provider": "syseng_native_fixture",
        "model_providers.syseng_native_fixture.name": "Syseng loopback fixture",
        "model_providers.syseng_native_fixture.base_url": f"http://127.0.0.1:{port}/v1",
        "model_providers.syseng_native_fixture.wire_api": "responses",
        "model_providers.syseng_native_fixture.env_key": "SYSENG_FIXTURE_AUTH",
        "model_providers.syseng_native_fixture.supports_websockets": False,
        "mcp_servers.syseng.command": str(wrapper),
        "mcp_servers.syseng.required": True,
        "mcp_servers.syseng.default_tools_approval_mode": "auto",
        "mcp_servers.syseng.tools.syseng_generate_source.approval_mode": "approve",
        "features.apps": False, "features.mcp_lazy_stdio_startup": False,
        "approval_policy": "never", "sqlite_home": str(case / "db"), "log_dir": str(case / "logs"),
        "web_search": "disabled", "analytics.enabled": False,
    }
    command = ["/usr/bin/sandbox-exec", "-f", str(profile), str(codex), "exec",
               "--ignore-user-config", "--ignore-rules", "--ephemeral", "--skip-git-repo-check",
               "--json", "-s", "read-only", "-C", str(case / "workspace"), "-m", "gpt-5.4"]
    for key, value in overrides.items():
        command.extend(["-c", f"{key}={json.dumps(value)}"])
    command.append("Run the requested UC05 native verification steps.")
    environment = {"PATH":"/opt/homebrew/bin:/usr/bin:/bin", "TMPDIR":str(case),
                   "NO_PROXY":"127.0.0.1", "SYSENG_FIXTURE_AUTH":"local-fixture-key"}
    try:
        with (case / "codex-events.jsonl").open("w") as stdout, (case / "codex.stderr").open("w") as stderr:
            process = subprocess.run(command, env=environment, stdout=stdout, stderr=stderr,
                                     stdin=subprocess.DEVNULL, timeout=110)
    finally:
        server.shutdown()
        thread.join()
        server.server_close()
    assert digest(identity) == identity_before
    assert process.returncode == 0, (case, (case / "codex.stderr").read_text())
    assert server.discovery and all(seen == bool(keys) for seen in server.discovery), (case, server.discovery)
    events = [json.loads(line) for line in (case / "codex-events.jsonl").read_text().splitlines()]
    return [event["item"] for event in events if event["type"] == "item.completed" and event["item"]["type"] == "mcp_tool_call"]


def host_records(case):
    records = []
    for line in (case / "host.stderr").read_text().splitlines():
        try:
            value = json.loads(line)
        except json.JSONDecodeError:
            continue
        if isinstance(value, dict):
            records.append(value)
    return records


def matching_reports(case, decision, effects, count):
    records = host_records(case)
    reports = [record["sysengObservation"] for record in records if "sysengObservation" in record]
    assert len(reports) == count, reports
    assert len({report["attemptId"] for report in reports}) == count, reports
    assert all(report["decision"] == decision and report["effectOutcomes"] == effects for report in reports), reports
    peers = {role: {entry["peerPid"] for entry in records if entry.get("sysengNativeRole") == role}
             for role in ("host", "adapter")}
    assert peers["host"] and peers["adapter"] and not peers["host"] & peers["adapter"], peers
    dispositions = [record for record in records if "sysengNativeWrite" in record]
    expected = count if effects else 0
    assert len(dispositions) == expected, dispositions
    assert len({entry["invocationId"] for entry in dispositions}) == expected, dispositions
    if effects:
        assert {entry["attemptId"] for entry in dispositions} == {report["attemptId"] for report in reports}
    assert all(entry["sysengNativeWrite"] == "confirmed" for entry in dispositions), dispositions
    assert all(entry["admittedRevision"] == entry["currentRevision"] == "initial-approved"
               for entry in dispositions), dispositions


def verify_generated_go(case, go, calls):
    assert len(calls) == 2
    outputs = {}
    for call in calls:
        assert call["tool"] == TOOL and call["status"] == "completed", call
        args = call.get("arguments", {})
        if isinstance(args, str):
            args = json.loads(args)
        key = args["model"]["snapshotKey"]
        expected_operator, expected_truth = {"and": ("&&", "false false false true\n"),
                                              "or": ("||", "false true true true\n")}[key]
        result = call["result"]
        reply = result["structured_content"]
        assert reply == json.loads(result["content"][0]["text"])
        assert reply["replyLanguage"] == "Go" and not reply["incomplete"]
        for area in ("blockers","remainingImplementation","affectedParts","unresolvedDependencies"):
            assert reply[area] == [], reply
        assert reply["returnedFiles"] == ["Client/Use.go", "Logic/Ready.go"]
        assert reply["files"] == [{"path":"Client/Use.go","contents":CLIENT_GO},
                                  {"path":"Logic/Ready.go","contents":LOGIC_GO.replace("OPERATOR",expected_operator)}]
        output = case / ("output-" + key)
        output.mkdir()
        (output / "go.mod").write_text(f"module {MODULE}\n\ngo 1.27\n")
        (output / "main.go").write_text(TRUTH_TABLE)
        for file in reply["files"]:
            path = output / file["path"]
            path.parent.mkdir(exist_ok=True)
            path.write_text(file["contents"])
        observed = subprocess.check_output([str(go), "run", "."], cwd=output, text=True)
        assert observed == expected_truth, (key, observed)
        outputs[key] = observed
    assert len(outputs) == 2
    matching_reports(case, "passed", ["effect produced"], 2)


def verify_denial(case, calls, decision):
    assert len(calls) == 1 and calls[0]["tool"] == TOOL
    text = json.dumps(calls[0])
    assert decision in text and "Client/Use.go" not in text and "Logic/Ready.go" not in text, calls
    assert not ((calls[0].get("result") or {}).get("structured_content") or {}).get("files"), calls
    matching_reports(case, decision, [], 1)


def verify_unreleased_backends(case, calls):
    assert len(calls) == len(UNRELEASED_BACKENDS), calls
    observed = set()
    for call in calls:
        assert call["tool"] == TOOL and call["status"] == "failed", call
        language = call["arguments"]["targetLanguage"]
        assert language in UNRELEASED_BACKENDS, call
        result = call.get("result") or {}
        messages = [item.get("text", "") for item in result.get("content", [])]
        messages.append((call.get("error") or {}).get("message", ""))
        assert any("agent dispatch refused: source generation could not complete" in message
                   for message in messages), call
        reply = result.get("structured_content") or {}
        assert not reply.get("files") and not reply.get("returnedFiles"), call
        observed.add(language)
    assert observed == set(UNRELEASED_BACKENDS), calls
    matching_reports(case, "passed", [], len(calls))


def verify_typed_blocker(case, calls):
    assert len(calls) == 1 and calls[0]["status"] == "completed", calls
    result = calls[0]["result"]
    reply = result["structured_content"]
    assert reply == json.loads(result["content"][0]["text"])
    assert reply["files"] == [] and reply["returnedFiles"] == [], reply
    assert "unusable target language" in reply["blockers"], reply
    matching_reports(case, "passed", ["effect produced"], 1)


def verify_unpaired_report(case, calls):
    assert len(calls) == 1 and calls[0]["status"] == "failed", calls
    records = host_records(case)
    reports = [record["sysengObservation"] for record in records if "sysengObservation" in record]
    assert len(reports) == 1 and reports[0]["decision"] == "applicable approved workflow unresolved", reports
    assert reports[0]["effectOutcomes"] == []
    assert any(entry.get("sysengNativeRole") == "host" for entry in records), records
    assert not any(entry.get("sysengNativeRole") == "adapter" or "sysengNativeWrite" in entry
                   for entry in records), records


def native_config(root, args, snapshots):
    scratch = root / "s"
    modules = root / "m"
    scratch.mkdir(mode=0o700)
    modules.mkdir(mode=0o700)
    caller = {"ProjectId":"native-source","PrincipalId":"native-agent","Role":"agent"}
    return {
        "Enabled": True, "Caller": caller, "ProfileID": "installed-codex",
        "RecordsPath": str(root / "records.sqlite"), "ScratchParent": str(scratch),
        "GitExecutable": str(args.git), "SysMLExecutable": str(args.sysml),
        "InvocationTimeout": 30 * 10**9, "Snapshots": snapshots,
        "GoModule":{"Executable":str(args.go),"SHA256":digest(args.go),"ScratchRoot":str(modules)},
        "Policies":[{"Caller":caller, "Operation":TOOL, "PolicyRevision":"initial-approved",
                     "Workflow":"NativeGo", "Step":"Generate", "RequiredTool":TOOL,
                     "RequiredStep":"Generate", "StepPermits":True}],
    }


def verify_protected_egress(root, go, project):
    logical = project / "src/Syseng/broker/native_go_egress_replay_test.go"
    physical = Path(__file__).resolve().parent / "egress/fixture.go"
    overlay = root / "native-egress-overlay.json"
    overlay.write_text(json.dumps({"Replace": {str(logical): str(physical)}}))
    with (root / "native-egress.log").open("w") as log:
        subprocess.run([str(go), "test", "-v", "-race", "-count=1", "-tags=syseng_native_egress_test",
                        f"-overlay={overlay}", "-run=^TestNativeSource", "./src/Syseng/broker"],
                       cwd=project, stdout=log, stderr=subprocess.STDOUT, check=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for option in ("--syseng","--codex","--go","--git","--sysml","--evidence"):
        parser.add_argument(option, type=Path, required=True)
    args = parser.parse_args()
    assert all(path.is_absolute() for path in vars(args).values())
    root = args.evidence
    root.mkdir(mode=0o700)
    repo, snapshots = make_snapshots(root, args.git)
    original_status = git(args.git, repo, "status", "--porcelain")
    source_paths = sorted((repo / "model").glob("*.sysml")) + [repo / "go.mod"]
    original_bytes = {p: digest(p) for p in source_paths}
    cfg = native_config(root, args, snapshots)
    (root / "tool-identities.json").write_text(json.dumps({
        name:{"path":str(getattr(args,name)),"sha256":digest(getattr(args,name))}
        for name in ("syseng","codex","go","git","sysml")
    }, indent=2) + "\n")
    initial = root / "enabled"
    responses = run_codex(initial, args.codex, args.syseng, cfg, ("and","or"))
    verify_generated_go(initial, args.go, responses)

    unusable = root / "typed-blocker"
    verify_typed_blocker(unusable, run_codex(unusable, args.codex, args.syseng, cfg, ("unusable",)))

    unreleased = root / "unreleased-backends"
    verify_unreleased_backends(unreleased, run_codex(unreleased, args.codex, args.syseng, cfg, UNRELEASED_BACKENDS))

    malformed = root / "malformed"
    verify_unpaired_report(malformed, run_codex(malformed, args.codex, args.syseng,
                                              {**cfg,"InvocationTimeout":2 * 10**9}, ("malformed",)))

    off = root / "disabled"
    assert run_codex(off, args.codex, args.syseng, {**cfg,"Enabled":False}, ()) == []
    fixture_source = Path(__file__).with_name("policy_writer.go")
    writer = root / "policy-fixture-writer"
    project = Path(__file__).resolve().parents[3]
    subprocess.run([str(args.go),"build","-o",str(writer),str(fixture_source)], cwd=project, check=True)
    config = initial / "native.json"
    for case_name, action, reason in [
        ("updated-policy", "deny", "forbidden at current step; required step: Generate"),
        ("revoked-policy", "revoke", "applicable approved workflow unresolved"),
    ]:
        subprocess.run([str(writer),str(config),action], check=True)
        case = root / case_name
        verify_denial(case, run_codex(case, args.codex, args.syseng, cfg, ("and",)), reason)

    assert git(args.git, repo, "status", "--porcelain") == original_status
    assert {p:digest(p) for p in source_paths} == original_bytes
    assert not list((root / "s").iterdir()) and not list((root / "m").iterdir())
    verify_protected_egress(root, args.go, project)
    print("Verified stock Codex Go generation and both truth tables, feature-off discovery, and current SQLite denial and revocation across restarts.")


if __name__ == "__main__":
    main()
