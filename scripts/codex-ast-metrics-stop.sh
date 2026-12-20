#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
payload=
if [[ ! -t 0 ]]; then
    payload=$(cat)
fi

scope=$(python3 -c '
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

def implementation_digest():
    files = subprocess.check_output([
        "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--",
        "src", "planning", "scripts", "go.mod", "go.sum", ":(exclude)planning/task-ledger",
    ])
    digest = hashlib.sha256()
    for name in sorted(set(files.split(b"\0")) - {b""}):
        path = Path(os.fsdecode(name))
        try:
            if path.is_symlink():
                value = b"link\0" + os.fsencode(os.readlink(path))
            elif path.is_file():
                value = b"file\0" + path.read_bytes()
            else:
                continue
        except FileNotFoundError:
            continue
        digest.update(name + b"\0" + hashlib.sha256(value).digest())
    return digest.hexdigest()

try:
    event = json.load(sys.stdin)
except ValueError:
    event = {}
event = event if isinstance(event, dict) else {}
name = event.get("hook_event_name")
if name not in {"UserPromptSubmit", "Stop"}:
    print("lint")
    sys.exit(0)

session, turn = event.get("session_id"), event.get("turn_id")
if not all(isinstance(value, str) and value for value in (session, turn)):
    sys.exit(0)

key = hashlib.sha256(os.getcwdb() + b"\0" + session.encode()).hexdigest()
snapshot = Path(tempfile.gettempdir()) / f"syseng-ast-metrics-{key}"
try:
    saved_turn, before = json.loads(snapshot.read_text())
except (FileNotFoundError, ValueError):
    saved_turn, before = None, None

if name == "UserPromptSubmit":
    if saved_turn == turn:
        sys.exit(0)
    state = json.dumps([turn, implementation_digest()])
    with tempfile.NamedTemporaryFile(mode="w", dir=snapshot.parent, delete=False) as output:
        output.write(state)
    Path(output.name).replace(snapshot)
elif saved_turn == turn and before != implementation_digest():
    print("lint")
' <<< "$payload")
[[ "$scope" == lint ]] || exit 0

if output=$(ast-metrics lint 2>&1); then
    exit 0
fi
printf '%s\n' "$output" | python3 -c '
import json, sys

lines = sys.stdin.read().splitlines()
summary = next((line.strip() for line in reversed(lines) if line.strip()), "No lint output.")
if "msg=\"" in summary and summary.endswith("\""):
    summary = summary.split("msg=\"", 1)[1][:-1]
print(json.dumps({"systemMessage": f"AST Metrics lint: {summary} Run ast-metrics lint for details."}))'
