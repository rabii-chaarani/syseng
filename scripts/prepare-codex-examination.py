"""Build a project-bound, opt-in SysEng macOS examination pilot offline."""
import argparse
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
GIT = "/opt/homebrew/bin/git"


def output(*cmd, cwd=None):
    return subprocess.check_output(cmd, cwd=cwd)


def snapshot(args, root):
    def git(*cmd):
        return output(GIT, "--no-replace-objects", "--no-lazy-fetch", "--literal-pathspecs",
                      "--git-dir", args.git_dir, *cmd)

    if not re.fullmatch(r"[0-9a-f]{40}|[0-9a-f]{64}", args.commit) or git("cat-file", "-t", args.commit) != b"commit\n":
        raise ValueError("supply the full registered commit")
    if not re.fullmatch(r"[\w.-]+(?:/[\w.-]+)*", args.scope) or ".." in args.scope.split("/"):
        raise ValueError("supply a repository-relative source directory")
    blobs = {}
    for item in git("ls-tree", "-rz", args.commit, "--", args.scope).split(b"\0"):
        if not item:
            continue
        info, name = item.decode().split("\t", 1)
        mode, kind, oid = info.split()
        if kind != "blob" or mode not in ("100644", "100755") or not name.startswith(args.scope + "/"):
            raise ValueError("only committed regular source files in the selected directory are eligible")
        path = root / name
        if ".." in Path(name).parts or ".codebaseGraph" in Path(name).parts:
            raise ValueError("unsafe snapshot entry")
        path.parent.mkdir(parents=True, exist_ok=True)
        data = git("cat-file", "blob", oid)
        with path.open("xb") as target:
            target.write(data)
        blobs[name] = data
    if not blobs:
        raise ValueError("no files in selected scope")
    return blobs


def index(args, root, blobs):
    manifest = root / ".codebaseGraph" / "manifest.json"
    files = {}
    for name, meta in json.loads(manifest.read_bytes())["files"].items():
        digest = sha256(blobs[name]).hexdigest()
        if digest != meta["content_hash"] or (root / name).read_bytes() != blobs[name]:
            raise ValueError("graph source mismatch")
        files[name] = dict(Path=name, SHA256=digest, Sites=[])
    for node, kind in (("Function", "function"), ("Method", "method"), ("CallExpression", "call")):
        query = f"MATCH (f:{node}) RETURN f.path,f.label,f.line_start ORDER BY f.path,f.line_start,f.label LIMIT 1000"
        rows = json.loads(output(args.graph, "graph-query", query, "--limit", "1000", "--json", cwd=root))["rows"]
        for name, label, line in rows:
            if not label or not re.fullmatch(r"[A-Za-z_][A-Za-z_0-9]*", label):
                continue
            lines = blobs[name].decode().split("\n")
            if not line or line < 1 or line > len(lines) or not re.search(r"\b" + label + r"\b", lines[line - 1], re.ASCII):
                continue
            files[name]["Sites"].append(dict(Name=label, Kind=kind, Line=line))
    if not any(f["Sites"] for f in files.values()):
        raise ValueError("no independently matched graph locations")
    standalone=args.entry=="standalone"
    if standalone:
        tree=output(GIT, "--no-replace-objects","--no-lazy-fetch","--git-dir",args.git_dir,"ls-tree","-rz",args.commit)
        if not tree or any(v.startswith(b"160000 ") or v.lower().endswith(b".sysml") for v in tree.split(b"\0")):
            raise ValueError("standalone mode requires a verified tree without models or submodules")
    return dict(Scope=dict(projectId=args.project, snapshotId=args.commit), Standalone=standalone,
                Entry="model/SubmittedDraft.sysml" if standalone else args.entry,
                Directory=args.scope, Generation=sha256(manifest.read_bytes()).hexdigest(),
                Files=list(files.values()))


def provision(args, evidence):
    base = args.output
    base.mkdir(mode=0o700, parents=True, exist_ok=False)
    (base / "scratch").mkdir(mode=0o700)
    caller = dict(projectId=args.project, principalId="codex-pilot", role="agent")
    policies = []
    for tool, workflow, step in [("syseng_examine_codebase", "Codebase", "Model"),
                                 ("syseng_validate_drafts", "Codebase", "Model"),
                                 ("syseng_design", "NativeDesign", "Design")]:
        policies.append(dict(Caller=caller, Operation=tool, PolicyRevision="pilot-1", Workflow=workflow,
                             Step=step, RequiredTool=tool, RequiredStep=step, StepPermits=True))
    host = dict(Enabled=True, Caller=caller, ProfileID="installed-codex", RecordsPath=str(base/"records.sqlite"),
                ScratchParent=str(base/"scratch"), GitExecutable=GIT, SysMLExecutable=str(args.sysml),
                InvocationTimeout=60 * 10**9, Policies=policies,
                Snapshots=[dict(ProjectID=args.project, SelectionKey=args.commit, GitDir=str(args.git_dir),
                                CommitID=args.commit)])
    config = base / "project.json"
    config.write_text(json.dumps(dict(Host=host, Index=evidence), separators=(",", ":")))
    config.chmod(0o400)
    pin = sha256(config.read_bytes()).hexdigest()
    binary = base / "syseng"
    flags = f"-X 'main.examinationPath={config}' -X main.examinationDigest={pin}"
    subprocess.run([args.go, "build", "-mod=readonly", "-ldflags", flags, "-o", binary,
                    "./src/Syseng/cmd/syseng"], cwd=ROOT, check=True)
    if args.design_review:
        identity = "local.syseng.uc01.design"
        subprocess.run(["/usr/bin/codesign", "--force", "--sign", "-", "--options", "runtime",
                        "--timestamp=none", "-i", identity, binary], check=True)
        subprocess.run(["/usr/bin/codesign", "--verify", "--strict", "-R",
                        f'=identifier "{identity}"', binary], check=True)
    binary.chmod(0o500)
    (base / "SHA256SUMS").write_text(f"{sha256(binary.read_bytes()).hexdigest()}  syseng\n{pin}  project.json\n")
    print("Prepared", base, "for", args.project, args.commit, args.scope, flush=True)


def main():
    options = argparse.ArgumentParser(description=__doc__)
    for flag in ("go", "sysml", "git-dir", "graph", "output"):
        options.add_argument("--" + flag, type=lambda s: Path(s).resolve(), required=True)
    for flag in ("project", "commit", "scope", "entry"):
        options.add_argument("--" + flag, required=True)
    options.add_argument("--design-review", action="store_true",
                         help="sign and verify the ordinary standalone design reviewer before pinning")
    args = options.parse_args()
    os.umask(0o077)
    with tempfile.TemporaryDirectory(dir="/private/tmp", prefix="syseng-index-") as work:
        root = Path(work)
        blobs = snapshot(args, root)
        subprocess.run([args.graph, "build", "--mode", "changed", "--no-git", "--no-fts",
                        "--source-root", root, "--json"], stdout=subprocess.DEVNULL, cwd=root, check=True)
        evidence = index(args, root, blobs)
        provision(args, evidence)


if __name__ == "__main__":
    main()
