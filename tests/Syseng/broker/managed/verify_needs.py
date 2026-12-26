"""Qualify the initial Needs handoff on an isolated Darwin development installation."""
import json
import os
import subprocess
import tempfile
from pathlib import Path

from verify_provision import HERE, ROOT, overlay


def main():
    os.umask(0o077)
    inputs = overlay()
    broker = ROOT / "src/Syseng/broker"
    for name in ("renewal", "needs_install", "needs_peers", "needs_write"):
        inputs["Replace"][str(broker / (name + "_test.go"))] = str(HERE / (name + ".go.txt"))
    inputs["Replace"][str(broker / "projectRecords/needs_fixture.go")] = str(HERE / "needs_rules.go.txt")
    with tempfile.TemporaryDirectory(dir="/private/tmp") as scratch:
        path = Path(scratch) / "overlay.json"
        path.write_text(json.dumps(inputs))
        subprocess.run(["go", "test", "-race", "-mod=readonly", "-overlay", path,
                        "-v", "-count=1", "-timeout=5m", "-run", "^TestNativeNeeds",
                        "./src/Syseng/broker"], cwd=ROOT, check=True)


if __name__ == "__main__":
    main()
