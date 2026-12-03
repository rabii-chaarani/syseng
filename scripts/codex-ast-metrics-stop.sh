#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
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
