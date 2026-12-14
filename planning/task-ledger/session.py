"""Run the shared ledger audit at session start or on a repository change."""
import json
from pathlib import Path
import sqlite3
import subprocess
import sys


def main():
    checkout = Path(__file__).resolve().parents[2]
    common = subprocess.check_output(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=checkout, text=True,
    ).strip()
    root = Path(common).parent
    ledger = root / "planning/task-ledger"
    db = ledger / "syseng-tasks.sqlite3"
    if not db.exists():
        return
    with sqlite3.connect(db.as_uri() + "?mode=ro", uri=True) as connection:
        enabled = connection.execute(
            "SELECT 1 FROM sqlite_master WHERE name='plan_config' AND type='table'"
        ).fetchone()
    if not enabled:
        return
    result = subprocess.run(
        [sys.executable, str(ledger / "ledger.py"), "--db", str(db), "session"],
        cwd=root, capture_output=True, text=True, check=False,
    )
    if result.returncode:
        sys.exit(result.stderr or "Session audit failed")
    report = json.loads(result.stdout)
    if report.get("added") or report.get("suspended"):
        print(json.dumps({"added": report.get("added", []),
                          "suspended": report.get("suspended", [])}))


if __name__ == "__main__":
    main()
