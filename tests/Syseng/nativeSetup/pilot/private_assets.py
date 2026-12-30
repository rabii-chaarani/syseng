"""Build the local codebaseGraph pilot for review. Does not install or launch it."""
import argparse
import hashlib
import json
import os
import plistlib
import re
import stat
import tempfile
import shutil
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
LABEL = "local.syseng.codebasegraph.needs"
INSTALL = "/private/var/db/syseng-codebasegraph-install"
ROLES = ("installer", "bootstrap", "controller", "broker", "engineer", "bridge", "adapter", "host")
REVISION = "9321292cea1465f13df0dedb8ce00f8c04e05b57"
TREE = "cdabfd3205c5f8948667cd4c0dbe43221076b1b5"
GIT = Path("/Library/Developer/CommandLineTools/usr/bin/git")
SYSML = Path("/opt/homebrew/Cellar/opensysml/0.13.0/bin/sysml")
PINS = {
    "git": "5c5d6527325adcf024e229a9eb540cc0bdd21e1e23ce8f125cf3d8b3704e2659",
    "sysml": "fd1619dd5f68586709e543d39d1f6cd7bbfcfdd6d38f1169325acf07e9d380fe",
    "N1.patch": "3208e7e94605be9368e612c06e6e8d28091195b2cf635a938158fcc3efb2b43f",
    "expected.json": "1b76543671ac2d73068a0c735c06eda4d780ff86782cac4e317734846bd0edbb",
}
PACK = "objects/pack/pack-191626708059d313f42c83176db57c086c5f1a82"
SNAPSHOT = {
    "HEAD": "084c9fbc7c08b9a34cbe57a763ad347a151b74afbc1147bf3698d59ac21e6e7b",
    "shallow": "084c9fbc7c08b9a34cbe57a763ad347a151b74afbc1147bf3698d59ac21e6e7b",
    "config": "583e3939cc50830531b229f4cedc2565e444b5b94c16fb6635ecd5d98e9dcbc3",
    PACK+".idx": "e87a53cea92d16f2f3488dfc3ad8ece4afc72b652e2fec85b8b5ab6e88c042a6",
    PACK+".pack": "77b8c12c7f72e917e095ea30223c0687f8710342bf131eabda05a594a1ae8835",
    PACK+".rev": "9e322cfebd9840e812aa459c94f2ac3c971d25874bc129f07dfbcd98196cfb23",
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def job_bytes():
    return plistlib.dumps(dict(
        Label=LABEL, ProgramArguments=[INSTALL + "/bootstrap"],
        MachServices={LABEL + ".adapter": True, LABEL + ".host": True},
        KeepAlive=False, RunAtLoad=True, LaunchOnlyOnce=True, WorkingDirectory="/private/var/empty", Umask=0o077,
    ))


def read_plain(path):
    if path.resolve() != path or not stat.S_ISREG(path.lstat().st_mode):
        raise ValueError("not a canonical regular file")
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as f:
        if not stat.S_ISREG(os.fstat(f.fileno()).st_mode):
            raise ValueError("wrong input type")
        return f.read()


def copy_pinned(source, dest, pin):
    data = read_plain(source)
    if digest(data) != pin:
        raise ValueError("unreviewed input " + source.name)
    with dest.open("xb") as out:
        out.write(data)


def manifest(stage):
    names = set(ROLES) | set(PINS) | {"job.plist"} | {"model.git/"+name for name in SNAPSHOT}
    files = {str(p.relative_to(stage)) for p in stage.rglob("*") if p.is_symlink() or not p.is_dir()}
    if names != files:
        raise ValueError("incomplete or unexpected pilot assets")
    actual = {name: digest(read_plain(stage/name)) for name in sorted(names)}
    expected = {**PINS, "job.plist": digest(job_bytes())}
    expected.update({"model.git/"+k: v for k, v in SNAPSHOT.items()})
    if any(actual[k] != pin for k, pin in expected.items()) or len({actual[r] for r in ROLES}) != len(ROLES):
        raise ValueError("changed pin or duplicate role image")
    return actual


def duration(value):
    match = re.fullmatch(r"([1-9][0-9]{0,9})([smh])", value)
    if not match:
        raise ValueError("invalid duration")
    seconds = int(match[1]) * {"s": 1, "m": 60, "h": 3600}[match[2]]
    if seconds > ((1 << 63) - 1) // 1_000_000_000:
        raise ValueError("duration overflows Go time.Duration")
    return seconds


def build_env():
    return {
        "PATH": "/usr/bin:/bin", "LC_ALL": "C", "TMPDIR": "/private/tmp",
        "GOPATH": os.environ["GOPATH"], "GOCACHE": os.environ["GOCACHE"],
        "GOENV": "off", "GOWORK": "off", "GOPROXY": "off", "GOSUMDB": "off", "GOTOOLCHAIN": "local",
        "GOVCS": "*:off", "CGO_ENABLED": "1", "GOOS": "darwin", "GOARCH": "arm64",
        "CC": "/Library/Developer/CommandLineTools/usr/bin/clang",
        "SDKROOT": "/Library/Developer/CommandLineTools/SDKs/MacOSX.sdk",
    }


def toolchain():
    for name, expected in (
        ("go.mod","138aa4ecb0c0634249fe28d5258908a78f26af1413d5d76157221210cd9e05b7"),
        ("go.sum","568fce60a379b040cf699463b64f83a1dd0f9faf980d6130dedeb8461557d6cc"),
    ):
        if digest(read_plain(ROOT/name)) != expected:
            raise ValueError("unreviewed module input " + name)
    go = Path(shutil.which("go") or "/missing")
    if digest(read_plain(go)) != "d4f87582b3289f95d5913feeda16a0682e6ec9ac37b48a600b32b00fb58b1b81":
        raise ValueError("requires reviewed Go 1.27.4")
    cc = Path(build_env()["CC"])
    if digest(read_plain(cc)) != "fc5e3cbba6ad54059295cad716aacb05ace8235f5f7a6031f1d8c15d24bd6d66":
        raise ValueError("requires reviewed Apple clang 21")
    return go


def render_installer(stage, pins):
    if manifest(stage) != pins:
        raise ValueError("staged files changed")
    # Only fixed names, lengths and reviewed hashes go into the literal
    # script. The untrusted desktop can supply only a stream of bytes.
    lengths, moves = [], []
    template = (ROOT/"src/Syseng/nativeSetup/pilot/private_install.sh").read_text()
    fd, payload = tempfile.mkstemp(dir="/private/tmp",prefix="n1-assets-")
    try:
        with os.fdopen(fd, "wb") as output:
            for i,(name,pin) in enumerate(sorted(pins.items())):
                data = read_plain(stage/name)
                if digest(data) != pin:
                    raise ValueError("staged input changed during transfer")
                output.write(data)
                lengths.append(f"{i} {len(data)} {pin}")
                if name == "expected.json":
                    target,mode = "$controller/expected.json", "0600"
                elif name == "N1.patch":
                    target,mode = "$root/private/N1.patch", "0444"
                elif name.startswith("model.git/"):
                    target,mode = "$data/"+name, "0400"
                else:
                    target,mode = "$root/"+name, "0444" if name=="job.plist" else "0555"
                moves.append(f'pinned {i} "{target}" {pin} {mode}')
            output.flush()
            os.fsync(output.fileno())
        return (template.replace("@stage@",payload)
                .replace("@verified-files@", "\n".join(lengths))
                .replace("@destinations@", "\n".join(moves)))
    except BaseException:
        os.unlink(payload)
        raise


def build_role(stage, role, lifetime, timeout):
    image = stage/role
    flags = f"-X main.n1Role={role} -X main.n1SessionDuration={lifetime}"
    if role == "installer":
        flags += f" -X main.n1JobDigest={digest(job_bytes())} -X main.n1InvocationDuration={timeout}"
    subprocess.run([toolchain(),"build","-buildvcs=false","-trimpath","-mod=readonly","-tags","syseng_codebasegraph",
                    "-ldflags",flags,"-o",image,"./src/Syseng/broker/cmd/pilotlaunch"],
                   cwd=ROOT, env=build_env(), check=True)
    identity = LABEL+"."+role
    subprocess.run(["/usr/bin/codesign","--force","--sign","-","--options","runtime",
                    "--timestamp=none","-i",identity,image],check=True)
    subprocess.run(["/usr/bin/codesign","--verify","--strict","-R",f'=identifier "{identity}"',image],check=True)


def prepare(stage, snapshot, fixtures, lifetime, timeout):
    if os.geteuid()==0 or not re.fullmatch(r"/private/tmp/[A-Za-z0-9_./-]+",str(stage)) or stage.resolve()!=stage:
        raise ValueError("use a new private build path as the desktop user")
    duration(lifetime)
    duration(timeout)
    subprocess.run([toolchain(),"mod","verify"], cwd=ROOT,env=build_env(),check=True)
    stage.mkdir(mode=0o700,exist_ok=False)
    for name,source in (("git",GIT),("sysml",SYSML),("N1.patch",fixtures/"N1.patch"),("expected.json",fixtures/"expected.json")):
        copy_pinned(source,stage/name,PINS[name])
    for name, pin in SNAPSHOT.items():
        dest=stage/"model.git"/name
        dest.parent.mkdir(mode=0o700,parents=True,exist_ok=True)
        copy_pinned(snapshot/name,dest,pin)
    for folder in ("refs/heads","refs/tags","objects/info"):
        (stage/"model.git"/folder).mkdir(parents=True)
    (stage/"job.plist").write_bytes(job_bytes())
    for role in ROLES:
        build_role(stage, role, lifetime, timeout)
    return manifest(stage)


if __name__ == "__main__":
    os.umask(0o077)
    parser=argparse.ArgumentParser(description=__doc__)
    for arg in ("stage","snapshot","fixtures"):
        parser.add_argument("--"+arg,type=Path,required=True)
    parser.add_argument("--lifetime",required=True)
    parser.add_argument("--timeout",required=True)
    args=parser.parse_args()
    pins=prepare(**vars(args))
    script=render_installer(args.stage,pins)
    subprocess.run(["/bin/sh","-n"],input=script,text=True,check=True)
    with args.stage.with_suffix(".install.sh").open("x") as f:
        f.write(script)
    print(json.dumps({"inputs":pins,"installer":digest(script.encode())},indent=2))
