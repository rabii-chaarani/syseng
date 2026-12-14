"""Replay enrollment, crash, restoration and readback on a private development install."""
from pathlib import Path
import argparse
import json
import os
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[3]
PIN = "9321292cea1465f13df0dedb8ce00f8c04e05b57"


def overlay():
    mapping = {}
    for fixture in ("initializer", "provision", "launch", "provision_records"):
        folder = ROOT / "src/Syseng/broker"
        if fixture == "provision_records":
            folder /= "projectRecords"
        mapping[str(folder / (fixture + "_test.go"))] = str(HERE / (fixture + ".go.txt"))
    return {"Replace": mapping}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--git-dir", type=Path, required=True)
    parser.add_argument("--race", action="store_true")
    args = parser.parse_args()
    git = args.git_dir.resolve(strict=True)
    os.umask(0o077)
    if subprocess.check_output(["go", "env", "GOOS", "GOARCH"], text=True).splitlines() != ["darwin", "arm64"]:
        parser.error("requires Darwin arm64")
    subprocess.run(["/opt/homebrew/bin/git", "--no-replace-objects", "--no-lazy-fetch",
                    "--git-dir", str(git), "cat-file", "-e", PIN + "^{commit}"], check=True)
    with tempfile.TemporaryDirectory(dir="/private/tmp") as scratch:
        manifest = Path(scratch) / "overlay.json"
        manifest.write_text(json.dumps(overlay()))
        cmd = ["go", "test", "-mod=readonly", "-overlay", str(manifest), "-timeout=180s",
               "-v", "-count=1", "-run", "^Test(Provision|Deployment)"]
        if args.race:
            cmd.append("-race")
        subprocess.run([*cmd, "./src/Syseng/broker", "./src/Syseng/broker/projectRecords"], cwd=ROOT,
                       env=dict(os.environ, SYSENG_TEST_PROJECT_GIT=str(git), TMPDIR="/private/tmp"), check=True)


if __name__ == "__main__":
    main()
