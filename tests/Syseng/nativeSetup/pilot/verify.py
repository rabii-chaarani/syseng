"""Build and inspect a one-shot, no-grant macOS system transport rehearsal."""
import argparse
from hashlib import sha256
import os
from pathlib import Path
import plistlib
import re
import subprocess

ROOT = Path(__file__).resolve().parents[4]
PREFIX = "local.syseng.codebasegraph.pilot"
INSTALL = Path("/private/var/db/syseng-codebasegraph-pilot")
ROLES = ("bootstrap", "controller", "broker", "host", "adapter")
TEMPLATE = ROOT / "src/Syseng/nativeSetup/pilot/qualify.sh"


def require(ok, detail):
    if not ok:
        raise SystemExit(detail)


def digest(path):
    return sha256(path.read_bytes()).hexdigest()


def job():
    return dict(Label=PREFIX, ProgramArguments=[str(INSTALL/"bootstrap")],
                MachServices={PREFIX+".host": True, PREFIX+".adapter": True},
                WorkingDirectory="/private/var/empty", RunAtLoad=True,
                KeepAlive=False, Umask=0o077, StandardOutPath=str(INSTALL/"run.log"),
                StandardErrorPath=str(INSTALL/"errors.log"))


def inspect_template():
    require(TEMPLATE.is_file(), "No reviewed system rehearsal installer")
    subprocess.run(["/bin/sh", "-n", str(TEMPLATE)], check=True)
    text = TEMPLATE.read_text()
    for name in (*ROLES, "job.plist"):
        require(text.count("@"+name+"@") == 1, "missing or duplicate input pin for "+name)
    require(text.count("@stage@") == 1, "installer must name one staging directory")
    require("SYSENG_PILOT_VERIFIED" in text and "bootout" in text, "missing verification or teardown")


def build(stage):
    require(os.getuid() != 0, "build as the desktop user")
    require(re.fullmatch(r"/private/tmp/[A-Za-z0-9_./-]+", str(stage)), "use a private temporary build path")
    stage.mkdir(mode=0o700, parents=True, exist_ok=False)
    pins = {}
    for role in ROLES:
        binary = stage / role
        subprocess.run(["go", "build", "-trimpath", "-mod=readonly", "-tags", "syseng_pilot",
                        "-ldflags", "-X main.buildRole="+role, "-o", str(binary),
                        "./src/Syseng/broker/cmd/pilotlaunch"], cwd=ROOT,
                       env=dict(os.environ, CGO_ENABLED="1"), check=True)
        subprocess.run(["/usr/bin/codesign", "--force", "--sign", "-", "--options", "runtime",
                        "--timestamp=none", "-i", PREFIX+"."+role, binary], check=True)
        subprocess.run(["/usr/bin/codesign", "--verify", "--strict", "-R",
                        f'=identifier "{PREFIX}.{role}"', binary], check=True)
        pins[role] = digest(binary)
    require(len(set(pins.values())) == len(ROLES), "duplicate role artifact")
    plist = stage/"job.plist"
    plist.write_bytes(plistlib.dumps(job()))
    pins[plist.name] = digest(plist)
    script = TEMPLATE.read_text().replace("@stage@", str(stage))
    for name, pin in pins.items():
        script = script.replace("@"+name+"@", pin)
    installer = stage/"qualify.sh"
    installer.write_text(script)
    subprocess.run(["/bin/sh", "-n", str(installer)], check=True)
    require(subprocess.run(["/bin/sh", str(installer)]).returncode == 77,
            "unprivileged execution must refuse before installation")
    print("Reviewed inputs for independent verification", pins)
    print("One-shot script SHA-256", digest(installer))


if __name__ == "__main__":
    os.umask(0o077)
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--build", type=Path)
    args = parser.parse_args()
    inspect_template()
    if args.build:
        build(args.build.resolve())
