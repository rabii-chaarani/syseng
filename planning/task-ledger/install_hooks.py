"""Install the session audit alongside existing local Codex hooks."""
import json
import os
from pathlib import Path
import tempfile


def install(root):
    path = root / ".codex/hooks.json"
    path.parent.mkdir(exist_ok=True)
    original = path.read_bytes() if path.exists() else None
    config = json.loads(original) if original else {}
    hooks = config.setdefault("hooks", {})
    command = 'python3 "$(git rev-parse --show-toplevel)/planning/task-ledger/session.py"'
    handler = {"type": "command", "command": command, "timeout": 30}
    for event in ("SessionStart", "Stop"):
        entries = hooks.setdefault(event, [])
        if not any(h.get("command") == command for group in entries for h in group.get("hooks", [])):
            entries.append({"hooks": [handler]})
    if original and json.loads(original) == config:
        return
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False, mode="w") as output:
        json.dump(config, output, indent=2)
        output.write("\n")
    candidate = Path(output.name)
    try:
        if (path.read_bytes() if path.exists() else None) != original:
            raise RuntimeError("Hook configuration changed during installation")
        os.replace(candidate, path)
    finally:
        candidate.unlink(missing_ok=True)


if __name__ == "__main__":
    install(Path(__file__).resolve().parents[2])
