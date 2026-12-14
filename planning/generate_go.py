"""Compile standalone Go from the approved Syseng architecture."""

import argparse
from dataclasses import asdict
from hashlib import sha256
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

sys.dont_write_bytecode = True

from generate_scaffold import ROOT, snapshot_model
from go_compiler_cases import verification_cases
from go_compiler_contracts import MODULE
from go_compiler_emit import generate
from go_compiler_graphs import export_behaviors
from go_compiler_inventory import inventory
from go_compiler_model import SUBJECT, discover, export_model
from go_compiler_publish import MANIFEST, digest, drift, publish, read
from go_compiler_replay import direct_replays, verification_helpers, verification_model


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


def generated_tests(cases):
    fixtures = ROOT / "tests" / "model" / "go_fixtures"
    for case in cases:
        fixture = fixtures / (case.id + ".go.txt")
        if fixture.is_file():
            component = f"{MODULE}/src/{'/'.join(case.owner)}"
            text = fixture.read_text(encoding="utf-8").replace("{{component}}", component)
            yield case.path, "// Code generated from a modeled verification fixture. DO NOT EDIT.\n" + text


def dependency_layers(go, destination, environment):
    data = run([go, "list", "-json", "./..."], destination, environment)
    decoder = json.JSONDecoder()
    packages = {}
    while data.strip():
        item, end = decoder.raw_decode(data.lstrip())
        data = data.lstrip()[end:]
        dependencies = {name for group in ("Imports", "TestImports", "XTestImports")
                        for name in item.get(group, ())}
        dependencies.discard(item["ImportPath"])
        packages[item["ImportPath"]] = dependencies
    local = packages.keys()
    pending = {name: references & local for name, references in packages.items()}
    levels = []
    while pending:
        ready = sorted(name for name, references in pending.items() if not references.intersection(pending))
        if not ready:
            raise ValueError("The generated Go package graph has an import cycle")
        levels.append(ready)
        for name in ready:
            del pending[name]
    return levels


def compile_snapshot(sysml, go, snapshot, verify=False):
    environment = go_environment(snapshot)
    sysml_version = run([sysml, "-version"], ROOT)
    go_version = run([go, "version"], ROOT, environment)
    if not sysml_version.startswith("sysml v0.13.0\n") or " go1.27.4 " not in go_version:
        raise ValueError("Generation requires OpenSysML 0.13.0 and Go 1.27.4")
    revision, sources = snapshot_model(snapshot)
    model = export_model(sysml, snapshot, sources)
    graphs = export_behaviors(sysml, snapshot, sources, model, discover(model, SUBJECT))
    scope = inventory(model, snapshot, graphs, SUBJECT)
    binding_source = ROOT / "planning" / "go_compiler_bindings.json"
    bindings = json.loads(binding_source.read_bytes()) if binding_source.is_file() else []
    action_bindings = []
    files, traces = generate(model, scope, graphs, revision, bindings, action_bindings=action_bindings)
    cases = verification_cases(model, scope, graphs)
    files.update(generated_tests(cases))
    unverifiable = {}
    native_report = None
    if verify:
        registry = json.loads((ROOT / "tests" / "model" / "Stage9_scenarios.json").read_text(encoding="utf-8"))
        native_report = snapshot / "native-verification.json"
        native_environment = {**os.environ, "PATH": str(sysml.parent) + os.pathsep + os.environ.get("PATH", ""),
                              "PYTHONDONTWRITEBYTECODE": "1"}
        run([sys.executable, ROOT / "tests/model/check_modeled_verification.py", "--report", native_report],
            ROOT, native_environment, timeout=900)
        native = json.loads(native_report.read_text(encoding="utf-8"))
        if native["model_sha256"] != revision or native["tool_sha256"] != sha256(sysml.read_bytes()).hexdigest():
            raise ValueError("The native verification oracle used a different model or executable")
        test_model, test_stage, test_sources = verification_model(ROOT, snapshot, sysml, model, registry, cases, files)
        test_scope, test_graphs, helpers = verification_helpers(
            sysml, test_stage, test_sources, test_model, scope, graphs, cases, registry, files,
        )
        replays, unverifiable = direct_replays(test_model, test_model, test_scope, test_graphs, cases,
                                              registry, native["results"], files, helpers)
        files.update(replays)

    destination = snapshot / "candidate"
    destination.mkdir()
    shutil.copy2(ROOT / "go.mod", destination / "go.mod")
    for support in ("modelvalue", "modelruntime"):
        relative = Path("src") / "Syseng" / support
        shutil.copytree(ROOT / relative, destination / relative)
    for path, text in files.items():
        generated = destination.joinpath(*path)
        generated.parent.mkdir(parents=True, exist_ok=True)
        generated.write_text(text, encoding="utf-8")
    if files:
        gofmt = go.with_name("gofmt" + go.suffix)
        run([gofmt, "-w", *("/".join(path) for path in files)], destination, environment)
    layers = dependency_layers(go, destination, environment)
    tests = subprocess.run([go, "test", "-json", "-count=1", "./..."], cwd=destination, env=environment,
                           capture_output=True, text=True, timeout=300)
    (destination / "go-test.jsonl").write_text(tests.stdout + tests.stderr, encoding="utf-8")
    if native_report:
        shutil.copy2(native_report, destination / native_report.name)
    passed = {event.get("Test") for event in map(json.loads, (line for line in tests.stdout.splitlines()
                                                             if line.startswith("{")))
              if event.get("Action") == "pass"}
    contents = {"/".join(path): destination.joinpath(*path).read_bytes() for path in files}
    verified = {case.id for case in cases if "Test" + case.id.replace("-", "") in passed}
    manifest = {
        "version": 1,
        "model": revision,
        "openSysML": sha256(sysml.read_bytes()).hexdigest(),
        "go": go_version.strip(),
        "coverage": {
            "components": len(scope.architecture), "actions": len(scope.actions),
            "lifecycles": len(scope.machines),
            "transitions": sum(len(machine.get("transitions") or ()) for machine in scope.machines.values()),
            "expressionSites": len(scope.sites), "calculations": len(scope.calculations),
        },
        "files": {name: digest(data) for name, data in contents.items()},
        "traces": traces,
        "actionBindings": action_bindings,
        "buildBatches": layers,
        "nativeReplay": verify,
        "observationBindings": bindings,
        "verification": [{**asdict(case), "goTestPassed": case.id in verified} for case in cases],
        "untranslatedProcedures": unverifiable,
    }
    contents[MANIFEST] = (json.dumps(manifest, indent=2, sort_keys=True) + "\n").encode()
    (destination / MANIFEST).write_bytes(contents[MANIFEST])
    if verify and tests.returncode == 0:
        fixture_environment = {**environment, "GO": str(go), "SYSML": str(sysml),
                               "SYSENG_GO_CANDIDATE": str(destination), "PYTHONDONTWRITEBYTECODE": "1"}
        run([sys.executable, ROOT / "tests/model/test_go_compiler_model.py",
             "-k", "test_selected_owner_has_exact_go_contract_bytes_without_writes"],
            ROOT, fixture_environment)
    return destination, contents, cases, verified, tests.returncode


def install_candidate(destination, contents, scratch, legacy_files):
    manifest = json.loads(contents[MANIFEST])
    missing = sorted(case["id"] for case in manifest["verification"] if case["procedure"]
                     and not case["goTestPassed"])
    if missing or not manifest["nativeReplay"]:
        raise ValueError("Go verification is incomplete for " + ", ".join(missing))
    current, _ = snapshot_model(scratch / "publish-check")
    if current != manifest["model"]:
        raise ValueError("The source model changed during candidate verification")
    binding_source = ROOT / "planning" / "go_compiler_bindings.json"
    current_bindings = json.loads(binding_source.read_bytes()) if binding_source.is_file() else []
    if current_bindings != manifest["observationBindings"]:
        raise ValueError("The provider bindings changed during candidate verification")
    for support in ("modelvalue", "modelruntime"):
        relative = Path("src") / "Syseng" / support
        generated = {path.name: path.read_bytes() for path in (destination / relative).glob("*.go")}
        current_sources = {path.name: path.read_bytes() for path in (ROOT / relative).glob("*.go")}
        if generated != current_sources:
            raise ValueError(f"Runtime sources changed during candidate verification: {relative}")
    return publish(ROOT, contents, legacy_files)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml", help="Path to the pinned OpenSysML executable.")
    parser.add_argument("--go", default="go", help="Path to the pinned Go executable.")
    parser.add_argument("--verify", action="store_true", help="Replay the pinned native procedures and compare Go observations.")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--check", action="store_true", help="Report drift without editing the workspace.")
    mode.add_argument("--output", type=Path, help="Save the tested candidate in a new directory.")
    args = parser.parse_args()
    try:
        migration = ROOT / "planning" / "go_compiler_legacy.json"
        legacy_files = json.loads(migration.read_bytes())["files"] if migration.is_file() else {}
        with TemporaryDirectory(prefix="syseng-go-candidate-") as folder:
            accepted_manifest = read(ROOT, MANIFEST) if args.check else None
            checking_verified_output = accepted_manifest and json.loads(accepted_manifest).get("nativeReplay")
            verify = args.verify or checking_verified_output or not (args.output or args.check)
            destination, contents, cases, verified, failures = compile_snapshot(
                executable(args.sysml), executable(args.go), Path(folder), verify,
            )
            if args.output:
                shutil.copytree(destination, args.output)
                print(f"Compiler candidate: {args.output.resolve()}")
                print(f"Go tests passed for {len(verified)} of {len(cases)} modeled verification cases.")
                if failures:
                    parser.exit(1, "The candidate has failing Go tests. See go-test.jsonl in the output directory.\n")
                return
            if args.check:
                changed = drift(ROOT, contents, legacy_files)
                for name in changed:
                    print(name)
                if changed:
                    parser.exit(1, f"{len(changed)} generated paths differ from the workspace.\n")
                if failures:
                    parser.exit(1, "The candidate has failing Go tests.\n")
                return
            if failures:
                raise ValueError("The staged Go verification tests failed")
            for name in install_candidate(destination, contents, Path(folder), legacy_files):
                print(ROOT / name)
    except (OSError, ValueError, subprocess.TimeoutExpired) as error:
        parser.exit(1, f"Go generation: {error}\n")


if __name__ == "__main__":
    main()
