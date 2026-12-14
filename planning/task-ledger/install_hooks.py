"""Install the session audit alongside existing local Codex hooks."""
import json
import os
from pathlib import Path
import tempfile


def install(root):
    path = root / ".codex/hooks.json"
    path.parent.mkdir(exist_ok=True)
    if not path.exists():
        with path.open("x") as new_file:
            new_file.write("{}")
    original = path.read_bytes()
    config = json.loads(original)
    hooks = config.setdefault("hooks", {})
    command = 'python3 "$(git rev-parse --show-toplevel)/planning/task-ledger/session.py"'
    handler = {"type": "command", "command": command, "timeout": 30}
    for event in ("SessionStart", "Stop"):
        entries = hooks.setdefault(event, [])
        if {"hooks": [handler]} not in entries:
            entries.append({"hooks": [handler]})
    if json.loads(original) == config:
        return
    publish(path, config, original)


def publish(path, config, original):
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False, mode="w") as output:
        json.dump(config, output, indent=2)
        output.write("\n")
    candidate = Path(output.name)
    try:
        if path.read_bytes() != original:
            raise RuntimeError("Hook configuration changed during installation")
        os.replace(candidate, path)
    finally:
        candidate.unlink(missing_ok=True)


if __name__ == "__main__":
    install(Path(__file__).resolve().parents[2])
