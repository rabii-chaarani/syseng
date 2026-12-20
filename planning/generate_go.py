"""Generate Go interface contracts from Syseng ports and their payloads."""

import argparse
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

sys.dont_write_bytecode = True

from go_compiler_contracts import Catalog
from go_compiler_model import ROOT, discover, export_model, resolve_connections, snapshot_model


def run(command, directory, environment=None, timeout=300):
    result = subprocess.run(command, cwd=directory, env=environment, capture_output=True, text=True, timeout=timeout)
    if result.returncode:
        raise ValueError((result.stdout + result.stderr).strip())
    return result.stdout


def executable(name):
    location = shutil.which(name)
    if location is None:
        raise ValueError(f"Executable not found: {name}")
    return Path(location).resolve()


def go_environment(snapshot):
    return {
        **os.environ, "PATH": os.defpath, "GOTOOLCHAIN": "local", "GOWORK": "off",
        "GOCACHE": str(snapshot / "gocache"), "GOPATH": str(snapshot / "gopath"),
        "GOTELEMETRYDIR": str(snapshot / "gotelemetry"),
    }


def compile_contracts(sysml, go, snapshot):
    environment = go_environment(snapshot)
    sysml_version = run([sysml, "-version"], ROOT)
    go_version = run([go, "version"], ROOT, environment)
    if not sysml_version.startswith("sysml v0.13.0\n") or " go1.27.4 " not in go_version:
        raise ValueError("Generation requires OpenSysML 0.13.0 and Go 1.27.4")
    revision, sources = snapshot_model(snapshot)
    model = export_model(sysml, snapshot, sources)
    architecture = discover(model)
    connections = resolve_connections(model, architecture)
    catalog = Catalog(model, architecture, {}, connections)

    candidate = snapshot / "candidate"
    files = []
    for path, text in catalog.render(revision):
        target = candidate.joinpath(*path)
        target.parent.mkdir(parents=True, exist_ok=True)
        with target.open("x", encoding="utf-8", newline="\n") as source:
            source.write(text)
        files.append(target)
    if not files:
        raise ValueError("The model has no interface contracts")
    gofmt = go.with_name("gofmt" + go.suffix)
    run([gofmt, "-w", *files], candidate, environment)

    # Repeated fields use the product's handwritten collection types.
    build = snapshot / "build"
    shutil.copytree(candidate, build)
    shutil.copy2(ROOT / "go.mod", build)
    support = Path("src/Syseng/modelvalue")
    shutil.copytree(ROOT / support, build / support)
    run([go, "build", "./..."], build, environment)
    return candidate


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml", help="Path to the pinned OpenSysML executable.")
    parser.add_argument("--go", default="go", help="Path to the pinned Go executable.")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--check", action="store_true", help="Compile contracts without writing output.")
    mode.add_argument("--output", type=Path, help="Write only Go interface contracts to a new directory.")
    args = parser.parse_args()
    if args.output and (args.output.exists() or args.output.is_symlink()):
        parser.error("The output directory must be new")
    try:
        with TemporaryDirectory(prefix="syseng-go-contracts-") as folder:
            candidate = compile_contracts(executable(args.sysml), executable(args.go), Path(folder))
            if args.output:
                shutil.copytree(candidate, args.output)
                print(f"Go interface contracts written to {args.output.resolve()}")
    except (OSError, ValueError, subprocess.TimeoutExpired) as error:
        parser.exit(1, f"Go generation: {error}\n")


if __name__ == "__main__":
    main()
