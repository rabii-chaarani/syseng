"""Independently verify generated action bindings and their Go dispatch path."""

import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import subprocess
import sys
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
sys.path[:0] = [str(ROOT / "planning"), str(ROOT / "tests" / "model")]

from go_compiler_action_bindings import RUNTIME_IMPORT
from go_compiler_emit import generate
from go_compiler_graphs import export_behaviors
from go_compiler_inventory import inventory
from go_compiler_model import SUBJECT, discover, export_model, snapshot_model


MANIFEST = ".opensysml-go.json"
RUNTIME = RUNTIME_IMPORT
RUNTIME_DIRECTORIES = ("src/Syseng/modelruntime", "src/Syseng/modelvalue")
PR1_BASELINE_MODEL_SHA256 = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
PR1_REVIEWED_RUNTIME_SHA256 = "9961d40bf14f40d739771e6445a11f3307c2cea0151abe06a8b391e8fc7f6a1b"
REVIEWED_RUNTIME_SHA256 = "19dbf7d6aea879f76edb926166e9deb6e4793f85527c2ed716a990b64ca10432"
UC08_REVIEWED_MODEL_SHA256 = "76373458a3dc008d611fbe2759c23c0aeb9221a3e33438c53d1f54bacfab9d63"
UC08_REVIEWED_RUNTIME_SHA256 = "5f35f9ba71f8a9c76d97feaca60cef96ad4a78e7e73835bfa66ee6758b5f88f9"
UC02_UC08_COMPOSED_MODEL_SHA256 = "710df4d46eba6378b59b5999aa6fd2316f4fc3c97ce233300f1893200d3a104a"
UC01_UC02_UC08_COMPOSED_MODEL_SHA256 = "42801e38e68d7fe3557d50b18e93b89669be9e844e6bd64b7b323a375a52866e"
UC01_PRODUCER_STAGE10_MODEL_SHA256 = "b445fc19573a9194cbc3b203b9352b51b0d75e0b7c8f6efc51797d07546fd3a3"
UC05_EMITTER_BASELINE_MODEL_SHA256 = "71a6602fa548b56c6d4b32187cbd9d6c5e7897bd0d2feb9b721830f37a0f3121"
UC05_EMITTER_IMPORT_CLEANUP_MODEL_SHA256 = "b895ce7345220854e2b0e52ac2f1242b9b11301e90318d24a1cea76533d1f4b5"
UC05_VERIFICATION_IMPORT_CLEANUP_MODEL_SHA256 = "3c5b1201eda02663a8e043493b8aaae85741eea13f7a1ae9d862cc351ded6090"
UC05_SELECTION_READ_FAILURE_MODEL_SHA256 = "21bae2722863822691008f25957d8078772561ddc0e279c2d92f73b604f6d22b"
UC05_VERIFICATION_IMPORT_CLEANUP_RUNTIME_SHA256 = "0885b4bc3a21387d68f2c7a78fe069eafdf2393d6cd57d6e2ea50d82f5fc6794"
UC01_WORKING_DRAFT_SOURCE_COMPOSED_MODEL_SHA256 = "623ad7474e4d519bf3c305d1b0d6452fdad94fccd160f608be3a1391fd01e68a"
# The 352-file first-use model uses the optional-enum codec from b3d2446.
# Keep this exact pair exclusive, including against the default fallback.
UC01_MANAGED_MODEL_SHA256 = "7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd"
UC01_MANAGED_RUNTIME_SHA256 = "e2a017e6f0c296488bea405e69c0724c839ab89078bceb378e9bd5a032f14f7a"
UC05_ESBUILD_RUNTIME_SHA256 = "22eaccc021591e30fc1341e34166c105a596837546eb170e2f49737ce0556560"
LEGACY_RUNTIME_BY_MODEL = {
    UC01_MANAGED_MODEL_SHA256: UC01_MANAGED_RUNTIME_SHA256,
    PR1_BASELINE_MODEL_SHA256: PR1_REVIEWED_RUNTIME_SHA256,
    UC08_REVIEWED_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
    UC02_UC08_COMPOSED_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
    UC01_UC02_UC08_COMPOSED_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
    UC01_PRODUCER_STAGE10_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
    UC05_EMITTER_BASELINE_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
    UC05_EMITTER_IMPORT_CLEANUP_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
    UC05_VERIFICATION_IMPORT_CLEANUP_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
    UC05_SELECTION_READ_FAILURE_MODEL_SHA256: UC08_REVIEWED_RUNTIME_SHA256,
}
ADDITIONAL_REVIEWED_RUNTIME_PINS = (
    (UC05_VERIFICATION_IMPORT_CLEANUP_MODEL_SHA256, UC05_VERIFICATION_IMPORT_CLEANUP_RUNTIME_SHA256),
    (UC05_SELECTION_READ_FAILURE_MODEL_SHA256, UC05_VERIFICATION_IMPORT_CLEANUP_RUNTIME_SHA256),
    (UC01_WORKING_DRAFT_SOURCE_COMPOSED_MODEL_SHA256, UC05_VERIFICATION_IMPORT_CLEANUP_RUNTIME_SHA256),
    (UC05_SELECTION_READ_FAILURE_MODEL_SHA256, UC05_ESBUILD_RUNTIME_SHA256),
)
RUNTIME_FILES = {
    "src/Syseng/modelruntime/machine.go": {
        "(*Instance).Start": (
            "run.behaviors(root.Entry, env, i.name)",
            "run.initial(i.graph, env)",
            "run.enter(target, env, i.name)",
        ),
        "(*execution).initial": ("r.behaviors(entry.Effect, env, graph.Scope)",),
        "(*execution).enter": (
            "r.behaviors(current.Entry, env, name)",
            "r.behaviors(current.Do, env, name)",
        ),
        "(*execution).transition": (
            "r.behaviors(source.Exit, env, scope)",
            "r.behaviors(link.Effect, event, name)",
            "r.enter(target, env, scope)",
        ),
        "(*execution).behaviors": ("r.body(item.Body, env, name)",),
    },
    "src/Syseng/modelruntime/run.go": {
        "(*execution).block": ("r.graph(body.Graph, local, scope)",),
        "(*execution).graph": (
            "site := stepScope(step, scope)",
            "r.perform(step, env, site)",
        ),
        "(*execution).body": (
            "r.block(stmt.Body, env, scope)",
            "branch := stmt.Else",
            "branch = stmt.Then",
            "r.block(branch, env, scope)",
        ),
        "(*execution).perform": (
            "r.program.table.SiteProviders[site]",
            "r.invoke(step.Performs[0], site, inputs)",
            "r.callProvider(site, local, step.Features, names)",
        ),
        "(*execution).invoke": (
            "r.program.action(name)",
            "r.program.table.Providers",
            "r.callProvider(site, local, graph.Parameters, nil)",
            "r.graph(graph, local, resolved)",
        ),
    },
    "src/Syseng/modelruntime/providers.go": {
        "(*execution).callProvider": (
            "callback := r.providers[site]",
            "callback(r.ctx, copySlots(input))",
        ),
    },
    "src/Syseng/modelruntime/tables.go": {
        "Load": ("json.Unmarshal([]byte(encoded), &program.table)", "program.link()"),
        "(*Program).action": ("p.table.Aliases[name]", "p.table.Actions[name]"),
    },
}


def _run(command, cwd, environment=None, timeout=300):
    try:
        result = subprocess.run(command, cwd=cwd, env=environment, capture_output=True,
                                text=True, timeout=timeout)
    except subprocess.TimeoutExpired as error:
        raise ValueError(f"Timed out running {command[0]}") from error
    if result.returncode:
        raise ValueError((result.stdout + result.stderr).strip())
    return result.stdout.strip()


def _unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"Duplicate JSON key {key!r}")
        result[key] = value
    return result


def _json(data, label):
    try:
        return json.loads(data, object_pairs_hook=_unique_object)
    except (TypeError, json.JSONDecodeError) as error:
        raise ValueError(f"Invalid {label}: {error}") from error


def _canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False)


def _executable(value, root):
    candidate = Path(value)
    if candidate.is_absolute():
        return candidate.resolve(strict=True)
    if candidate.parent != Path("."):
        return (root / candidate).resolve(strict=True)
    location = shutil.which(str(value))
    if location is None:
        raise ValueError(f"Executable not found: {value}")
    return Path(location).resolve(strict=True)


def digest(content):
    return hashlib.sha256(content).hexdigest()


def checked_path(root, name):
    path = PurePosixPath(name)
    if (path.is_absolute() or ".." in path.parts or "\\" in name or ":" in name
            or not path.parts or path.as_posix() != name):
        raise ValueError(f"Invalid generated path {name!r}")
    if name != MANIFEST:
        if path.parts[0] not in {"src", "tests"} or path.suffix != ".go":
            raise ValueError(f"Generated path is outside the Go tree: {name}")
    target = root
    for part in path.parts:
        target /= part
        try:
            attributes = target.lstat()
        except FileNotFoundError:
            continue
        if stat.S_ISLNK(attributes.st_mode) or getattr(attributes, "st_file_attributes", 0) & 1024:
            raise ValueError(f"Generated path crosses a link or reparse point: {target}")
    return target


def read(root, name):
    try:
        return checked_path(root, name).read_bytes()
    except FileNotFoundError:
        return None


def _source_name(path):
    if isinstance(path, tuple):
        path = PurePosixPath(*path)
    else:
        path = PurePosixPath(str(path))
    name = path.as_posix()
    if (path.is_absolute() or ".." in path.parts or not path.parts or "\\" in name
            or ":" in name or path.suffix != ".go"):
        raise ValueError(f"Invalid generated Go source path {name!r}")
    return name


def _read_observations(root):
    path = root / "planning" / "go_compiler_bindings.json"
    if not path.is_file():
        return []
    observations = _json(path.read_bytes(), "provider observations")
    if not isinstance(observations, list):
        raise ValueError("Provider observations must be a JSON list")
    return observations


def _format_and_compare(go, sources, manifest_files, checked_files, scratch):
    names = set(sources)
    missing = sorted(names - manifest_files.keys())
    if missing:
        raise ValueError("The manifest omits regenerated Go source: " + ", ".join(missing))

    expected_root = scratch / "expected"
    for name, source in sources.items():
        path = expected_root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(source, encoding="utf-8")

    gofmt = go.with_name("gofmt" + go.suffix)
    if not gofmt.is_file():
        raise ValueError(f"Pinned gofmt was not found beside {go}")
    _run([str(gofmt), "-w", *sorted(names)], expected_root)
    for name in sorted(names):
        if (expected_root / name).read_bytes() != checked_files[name]:
            raise ValueError(f"Generated Go differs from the compiler for {name}")


def _parse_runtime(go, root, runtime_files, scratch):
    helper = ROOT / "planning" / "go_binding_parser.go.txt"
    program = scratch / "binding-parser.go"
    program.write_bytes(helper.read_bytes())
    paths = []
    for name in RUNTIME_FILES:
        source = runtime_files[name]
        path = scratch / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(source)
        paths.append(str(path))
    environment = {
        **os.environ,
        "PATH": os.defpath,
        "GOTOOLCHAIN": "local",
        "GOWORK": "off",
        "GOPROXY": "off",
        "GOSUMDB": "off",
        "GOCACHE": str(scratch / "gocache"),
        "GOPATH": str(scratch / "gopath"),
        "GOTELEMETRYDIR": str(scratch / "gotelemetry"),
        "SYSENG_GO_SOURCES": json.dumps(paths),
    }
    output = _run([str(go), "run", str(program)], root, environment, timeout=300)
    parsed = _json(output, "Go runtime declarations")
    for source, methods in RUNTIME_FILES.items():
        declarations = parsed.get(str(scratch / source))
        if not isinstance(declarations, dict):
            raise ValueError(f"Go parser did not inspect {source}")
        for name, fragments in methods.items():
            nodes = declarations.get(name)
            if nodes is None or any(fragment not in nodes for fragment in fragments):
                raise ValueError(f"Runtime dispatch contract is missing from {source}:{name}")


def _runtime_fingerprint_for_model(model_sha256):
    return LEGACY_RUNTIME_BY_MODEL.get(model_sha256, REVIEWED_RUNTIME_SHA256)


def runtime_inputs(root):
    paths = [root / "go.mod"]
    sums = root / "go.sum"
    if sums.exists() or sums.is_symlink():
        paths.append(sums)
    for name in RUNTIME_DIRECTORIES:
        directory = root / name
        if directory.is_symlink():
            raise ValueError(f"Go runtime directory is a symbolic link: {name}")
        for path in directory.rglob("*"):
            if path.is_symlink():
                raise ValueError(f"Go runtime path is a symbolic link: {path.relative_to(root)}")
            if path.is_file():
                paths.append(path)

    fingerprint = hashlib.sha256()
    sources = {}
    for path in sorted(paths):
        name = path.relative_to(root).as_posix()
        if path.is_symlink():
            raise ValueError(f"Go module path is a symbolic link: {name}")
        data = path.read_bytes()
        fingerprint.update(name.encode() + b"\0" + hashlib.sha256(data).digest())
        sources[name] = data
    return fingerprint.hexdigest(), sources


def _reviewed_runtime(root, model_sha256=None):
    actual, sources = runtime_inputs(root)
    if (
        actual != _runtime_fingerprint_for_model(model_sha256)
        and (model_sha256, actual) not in ADDITIONAL_REVIEWED_RUNTIME_PINS
    ):
        raise ValueError("Source differs from the reviewed Go runtime fingerprint")
    return sources


def _validate_bindings(rows, sources):
    if not isinstance(rows, list) or not rows:
        raise ValueError("No generated action bindings were produced")
    seen = set()
    for row in rows:
        if not isinstance(row, dict) or set(row) != {
            "model", "occurrence", "route", "site", "table", "kind", "target",
        }:
            raise ValueError("An action binding has an unexpected structure")
        if (not isinstance(row["model"], str) or not row["model"]
                or not isinstance(row["route"], str) or not row["route"]
                or not isinstance(row["occurrence"], list) or not row["occurrence"]
                or any(not isinstance(part, str) or not part for part in row["occurrence"])):
            raise ValueError("An action binding has an invalid owner or route")
        site = row["site"]
        if (not isinstance(site, dict) or set(site) != {"graph", "location", "scope"}
                or not isinstance(site["graph"], str) or not site["graph"]
                or not isinstance(site["scope"], str) or not site["scope"]
                or not isinstance(site["location"], list)
                or any(not isinstance(part, (str, int)) or isinstance(part, bool)
                       for part in site["location"])):
            raise ValueError("An action binding has an invalid source site")
        table, target = row["table"], row["target"]
        if (not isinstance(table, dict) or set(table) != {"path", "symbol"}
                or not isinstance(target, dict) or set(target) != {"path", "package", "symbol"}
                or not isinstance(table["path"], str) or not isinstance(table["symbol"], str)
                or not re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", table["symbol"])
                or not isinstance(target["path"], str)
                or not isinstance(target["package"], str) or not isinstance(target["symbol"], str)):
            raise ValueError("An action binding has an invalid table or target")
        table_path = _source_name(table["path"])
        if table_path not in sources or not re.search(
                rf"(?m)^const\s+{re.escape(table['symbol'])}\s*=", sources[table_path]):
            raise ValueError(f"Action table is not declared at {table_path}:{table['symbol']}")
        if target["package"] != RUNTIME:
            raise ValueError("Action binding targets an unexpected runtime package")
        if row["kind"] == "interpreted":
            valid = (target["path"] == "src/Syseng/modelruntime/run.go"
                     and target["symbol"] in {"(*execution).perform", "(*execution).invoke"})
        elif row["kind"] == "provider-dispatch":
            valid = (target["path"] == "src/Syseng/modelruntime/providers.go"
                     and target["symbol"] == "(*execution).callProvider")
        else:
            valid = False
        if not valid:
            raise ValueError("Action binding targets an unexpected runtime dispatch")

        component = PurePosixPath(table_path).parent.parent
        program_path = (component / "behavior_program.gen.go").as_posix()
        api_path = (component / "behavior_api.gen.go").as_posix()
        program = sources.get(program_path, "")
        section = re.search(r"(?s)const behaviorTables = (.*?)\nvar behaviorProgram = ", program)
        if (not section or not re.search(rf"\b{re.escape(table['symbol'])}\b", section[1])
                or "modelruntime.Load(behaviorTables, expressions.Table)" not in program
                or "modelruntime.LoadWithObservations(behaviorTables, expressions.Table" not in program):
            raise ValueError(f"Action table is not linked to the owning program: {table_path}")
        api = sources.get(api_path, "")
        if "boundProgram(sites)" not in api:
            raise ValueError(f"The owning API does not load its behavior program: {api_path}")
        key = _canonical(row)
        if key in seen:
            raise ValueError("Duplicate generated action binding")
        seen.add(key)


def audit_go_bindings(root: Path, sysml: str, go: str, *, pr1_baseline=False,
                      required_model_sha256=None) -> list[dict]:
    """Regenerate bindings, verify their publication bytes, and check runtime dispatch."""
    root = Path(root).resolve(strict=True)
    if not root.is_dir():
        raise ValueError(f"Not a repository root: {root}")
    sysml = _executable(sysml, root)
    go = _executable(go, root)
    sysml_version = _run([str(sysml), "-version"], root)
    go_version = _run([str(go), "version"], root)
    if not sysml_version.startswith("sysml v0.13.0") or "go1.27.4" not in go_version:
        raise ValueError("Binding audit requires OpenSysML 0.13.0 and Go 1.27.4")

    manifest_bytes = read(root, MANIFEST)
    if manifest_bytes is None:
        raise ValueError("Generated Go manifest is missing")
    manifest = _json(manifest_bytes, "Go generation manifest")
    if not isinstance(manifest, dict) or manifest.get("version") != 1:
        raise ValueError("Unsupported Go generation manifest")
    if manifest.get("go") != go_version:
        raise ValueError("The manifest Go version does not match the pinned executable")
    if manifest.get("openSysML") != hashlib.sha256(sysml.read_bytes()).hexdigest():
        raise ValueError("The manifest OpenSysML hash does not match the pinned executable")

    manifest_files = manifest.get("files")
    if not isinstance(manifest_files, dict):
        raise ValueError("The Go manifest has no generated file hashes")
    checked_files = {}
    for name, expected_hash in manifest_files.items():
        if (not isinstance(name, str) or not isinstance(expected_hash, str)
                or not (name.startswith("src/") or name.startswith("tests/"))
                or PurePosixPath(name).suffix != ".go"):
            raise ValueError("The Go manifest contains an invalid file hash entry")
        content = read(root, name)
        if content is None or digest(content) != expected_hash:
            raise ValueError(f"Generated file hash mismatch: {name}")
        checked_files[name] = content

    observations = _read_observations(root)
    if _canonical(manifest.get("observationBindings")) != _canonical(observations):
        raise ValueError("The manifest provider observations are stale")
    with TemporaryDirectory(prefix="syseng-go-binding-audit-") as directory:
        scratch = Path(directory)
        model_snapshot = scratch / "model"
        revision, model_sources = snapshot_model(model_snapshot, root=root)
        if required_model_sha256 is not None and revision != required_model_sha256:
            raise ValueError("The binding verifier's model snapshot differs from the CLI-verified model")
        if manifest.get("model") != revision:
            raise ValueError("The manifest model hash does not match the source snapshot")
        runtime_files = _reviewed_runtime(root, revision)

        model = export_model(str(sysml), model_snapshot, model_sources, inherited=True)
        architecture = discover(model, SUBJECT)
        graphs = export_behaviors(str(sysml), model_snapshot, model_sources, model, architecture)
        scope = inventory(model, model_snapshot, graphs, SUBJECT)
        expected = []
        sources, _ = generate(model, scope, graphs, revision, observations,
                              action_bindings=expected)
        generated = {}
        for path, text in sources.items():
            name = _source_name(path)
            if name in generated:
                raise ValueError(f"Duplicate generated Go source path {name}")
            generated[name] = text
        if any(not isinstance(text, str) for text in sources.values()):
            raise ValueError("The compiler returned a non-text Go source")
        if any(not name.startswith("src/") for name in generated):
            raise ValueError("The Go compiler produced a non-production source path")
        if {name for name in manifest_files if name.startswith("src/")} != set(generated):
            raise ValueError("The manifest production source set does not match the compiler")
        if pr1_baseline:
            sources_under_src = {path.relative_to(root).as_posix() for path in (root / "src").rglob("*.go")
                                 if not path.name.endswith("_test.go")}
            expected_sources = set(generated) | {name for name in runtime_files if name.endswith(".go")}
            if sources_under_src != expected_sources:
                raise ValueError("The PR #1 Go source tree differs from the generated and reviewed runtime files")
        _validate_bindings(expected, generated)
        manifest_rows = manifest.get("actionBindings")
        if (not isinstance(manifest_rows, list)
                or _canonical(manifest_rows) != _canonical(expected)):
            raise ValueError("The manifest action bindings do not match the regenerated model")

        _format_and_compare(go, generated, manifest_files, checked_files, scratch)
        _parse_runtime(go, root, runtime_files, scratch)

    return manifest_rows
