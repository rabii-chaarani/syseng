"""Run the isolated Darwin arm64 owner controls. No live qualification."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile


SUITE = Path(__file__).resolve().parent
ROOT = SUITE.parents[3]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--race", action="store_true")
    parser.add_argument("--count", type=int, default=1)
    args = parser.parse_args()
    if args.count < 1:
        parser.error("count must be positive")
    platform = subprocess.check_output(["go", "env", "GOOS", "GOARCH"], text=True).splitlines()
    if platform != ["darwin", "arm64"]:
        parser.error("the native interview requires Darwin arm64")
    mapping = {str(ROOT / "src/Syseng/broker" / (name + "_test.go")):
               str(SUITE / (name + ".go.txt")) for name in ("initializer", "controls")}
    with tempfile.TemporaryDirectory() as scratch:
        overlay = Path(scratch) / "overlay.json"
        overlay.write_text(json.dumps({"Replace": mapping}))
        cmd = ["go", "test", "-mod=readonly", "-overlay", str(overlay), "-v",
               "-count", str(args.count), "-timeout=120s", "-run", "^Test(ManagedFirstUse|FirstNeeds)"]
        if args.race:
            cmd.append("-race")
        subprocess.run([*cmd, "./src/Syseng/broker"], cwd=ROOT, check=True)


if __name__ == "__main__":
    main()
