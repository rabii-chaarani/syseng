"""Validate the whole SysML model and check workflow complexity."""

import argparse
from collections import defaultdict
from dataclasses import dataclass
import json
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

from check_workflow_complexity import check_mci, report_complexity


EXPORT_TIMEOUT_SECONDS = 300
CHECKS = Path("tests/model/UC01_checks.sysml.txt")
IMPORT_KINDS = {"MembershipImport", "NamespaceImport"}
EXPORT_BOOKKEEPING = {
    "@id", "elementId", "ownedImport", "sysx:memberIndex", "sysx:positionalName",
    "sysx:sourceDocument", "sysx:sourceText", "sysx:sourceTail",
}


def display_path(path, snapshot):
    absolute = Path(path).resolve()
    return str(absolute.relative_to(snapshot)) if absolute.is_relative_to(snapshot) else path


def check_open_sysml(sysml, root, snapshot, sources):
    run = subprocess.run(
        [sysml, "-no-record-cache", "-validate", "-warnings-as-errors", "-format", "json",
         "-self-check-package", "SysengRules", str(snapshot / CHECKS), *map(str, sources)],
        cwd=root, capture_output=True, text=True, timeout=30,
    )
    try:
        report = json.loads(run.stdout)
    except ValueError as error:
        raise RuntimeError(f"OpenSysML did not return a validation report.\n{run.stderr or run.stdout}") from error
    if not isinstance(report, dict):
        raise RuntimeError("OpenSysML returned an invalid validation report.")

    problems = []
    for diagnostic in report.get("diagnostics") or []:
        if diagnostic["severity"] not in {"error", "warning"}:
            continue
        location = [display_path(diagnostic["file"], snapshot)] if diagnostic.get("file") else []
        location.extend(str(diagnostic[key]) for key in ("line", "column") if diagnostic.get(key))
        prefix = ":".join(location) + ": " if location else ""
        problems.append(f"{prefix}error[{diagnostic['code']}]: {diagnostic['message']}")
    checks = report.get("checks") or []
    for check in checks:
        if check["status"] != "holds":
            problems.extend(line.replace(str(snapshot) + "/", "") for line in check["lines"])
    summary = next((line for check in checks if check["subject"] == "Self-model check"
                    for line in check["lines"] if line.startswith("Self-model check:")), "")
    if not problems:
        if run.returncode or report["exit"] or report["status"] != "holds" or report.get("errors"):
            detail = "\n".join(report.get("errors") or []) or run.stderr or run.stdout
            raise RuntimeError(f"OpenSysML validation failed.\n{detail}")
        if not summary.endswith(", 0 violations, 0 unevaluated"):
            problems.append(f"error[self-check]: {summary or 'The self-model check returned no summary.'}")
    return summary, problems


def export_graph(sysml, root, snapshot, sources):
    output = snapshot / "resolved.json"
    output.unlink(missing_ok=True)
    try:
        run = subprocess.run(
            [sysml, "-no-record-cache", "-convert", "api-json", "-o", str(output), *map(str, sources)],
            cwd=root, capture_output=True, text=True, timeout=EXPORT_TIMEOUT_SECONDS,
        )
    except subprocess.TimeoutExpired as error:
        raise RuntimeError(f"OpenSysML export exceeded {error.timeout} seconds.") from None
    if run.returncode or not output.is_file():
        detail = (run.stderr or run.stdout).strip().replace(str(snapshot) + "/", "")
        raise RuntimeError(f"Could not export the resolved model.\n{detail}")
    graph = json.loads(output.read_text(encoding="utf-8"))
    if not isinstance(graph, list) or not graph:
        raise RuntimeError("OpenSysML did not export a model element array.")
    return graph


def reference(element, field):
    return (element.get(field) or {}).get("@id")


@dataclass(frozen=True)
class ImportStatement:
    element: dict
    path: Path
    start: int
    end: int

    @property
    def location(self):
        return self.path, self.element["sysx:sourceLine"], self.element["sysx:sourceColumn"]

    @property
    def duplicate_key(self):
        element = self.element
        return (self.path, reference(element, "owner"), element["@type"],
                tuple(target["@id"] for target in element["target"]), element["visibility"],
                element["isRecursive"], element["isImportAll"])


def import_statements(graph, snapshot, sources):
    by_id = {element["@id"]: element for element in graph}
    lines_by_file = {}
    statements = []
    for element in graph:
        if element["@type"] not in IMPORT_KINDS or element.get("isImplied"):
            continue
        if not element.get("target"):
            raise RuntimeError(f"The resolved graph has no target for import {element['@id']}.")
        owner = element
        while owner and not owner.get("sysx:sourceDocument"):
            owner = by_id.get(reference(owner, "owner"))
        if owner:
            path = (snapshot / owner["sysx:sourceDocument"]).resolve()
        elif len(sources) == 1:
            path = sources[0]
        else:
            raise RuntimeError(f"OpenSysML did not identify the source file of import {element['@id']}.")
        if path not in sources:
            raise RuntimeError(f"OpenSysML reported an import outside the model sources at {path}.")
        if path not in lines_by_file:
            lines_by_file[path] = path.read_bytes().splitlines(keepends=True)
        lines = lines_by_file[path]
        start = source_offset(lines, element["sysx:sourceLine"], element["sysx:sourceColumn"])
        end = source_offset(lines, element["sysx:sourceEndLine"], element["sysx:sourceEndColumn"])
        if end <= start:
            raise RuntimeError(f"OpenSysML reported an empty source range for import {element['@id']}.")
        statements.append(ImportStatement(element, path.relative_to(snapshot), start, end))
    return sorted(statements, key=lambda statement: statement.location)


def source_offset(lines, line, column):
    if not 1 <= line <= len(lines) or not 1 <= column <= len(lines[line - 1]) + 1:
        raise RuntimeError(f"OpenSysML reported an invalid import position at line {line}, column {column}.")
    return sum(map(len, lines[:line - 1])) + column - 1


def mask_import(snapshot, statement):
    path = snapshot / statement.path
    source = path.read_bytes()
    clause = source[statement.start:statement.end]
    # Keep the compiler's byte offsets and line numbers for all surviving declarations.
    masked = bytes(byte if byte in (10, 13) else 32 for byte in clause)
    path.write_bytes(source[:statement.start] + masked + source[statement.end:])
    return source, " ".join(clause.decode("utf-8").split())


def graph_shape(graph, omitted_import=None):
    omitted = set()
    if omitted_import is not None:
        omitted.add(omitted_import["@id"])
        owner = reference(omitted_import, "owner")
        children = defaultdict(list)
        for element in graph:
            children[reference(element, "owner")].append(element["@id"])
            if (element["@type"] == "OwningMembership"
                    and reference(element, "memberElement") == omitted_import["@id"]):
                omitted.add(element["@id"])
        pending = list(omitted)
        while pending:
            for child in children[pending.pop()]:
                if child not in omitted:
                    omitted.add(child)
                    pending.append(child)
        # A file-level import can be the only member of a synthetic root namespace.
        for element in graph:
            if (element["@id"] == owner and element["@type"] == "Namespace"
                    and element.get("sysx:sourceLine") is None
                    and all(member["@id"] in omitted for member in element.get("ownedRelationship", []))):
                omitted.add(owner)

    surviving = [element for element in graph if element["@id"] not in omitted]
    ordinals = {element["@id"]: index for index, element in enumerate(surviving)}

    def normalize(value):
        if isinstance(value, dict):
            if value.keys() == {"@id"}:
                return ordinals.get(value["@id"], value["@id"])
            return {key: normalize(member) for key, member in value.items() if key not in EXPORT_BOOKKEEPING}
        if isinstance(value, list):
            return [normalize(member) for member in value
                    if not isinstance(member, dict) or member.get("@id") not in omitted]
        return value

    # Generated IDs can change when a declaration is removed. Preserve the surviving
    # element order, source positions and all resolved references, including imports.
    return [normalize(element) for element in surviving]


def report_import_error(statement, code, clause):
    path, line, column = statement.location
    print(f"{path}:{line}:{column}: error[{code}]: {clause}", file=sys.stderr)


def check_imports(sysml, root, snapshot, sources, graph):
    statements = import_statements(graph, snapshot, sources)
    total_count = len(statements)
    seen = set()
    duplicate_count = 0
    for statement in statements:
        key = statement.duplicate_key
        if key in seen:
            _, clause = mask_import(snapshot, statement)
            report_import_error(statement, "duplicate-import", clause)
            duplicate_count += 1
        seen.add(key)

    if duplicate_count:
        _, problems = check_open_sysml(sysml, root, snapshot, sources)
        if problems:
            raise RuntimeError("The model did not validate after masking duplicate imports.\n" + "\n".join(problems))
        graph = export_graph(sysml, root, snapshot, sources)
        statements = import_statements(graph, snapshot, sources)

    current = {statement.location: statement for statement in statements}
    private_locations = [location for location, statement in current.items()
                         if statement.element["visibility"] == "private"]
    unused_count = 0
    for location in private_locations:
        statement = current[location]
        original, clause = mask_import(snapshot, statement)
        _, problems = check_open_sysml(sysml, root, snapshot, sources)
        if not problems:
            trial = export_graph(sysml, root, snapshot, sources)
            if graph_shape(graph, statement.element) == graph_shape(trial):
                report_import_error(statement, "unused-import", clause)
                unused_count += 1
                graph = trial
                current = {item.location: item for item in import_statements(graph, snapshot, sources)}
                continue
        (snapshot / statement.path).write_bytes(original)

    print(f"Import check: {total_count} imports, {duplicate_count} duplicate, {unused_count} unused.", flush=True)
    return duplicate_count + unused_count


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable")
    parser.add_argument("--cyclomatic", action="store_true",
                        help="Use the per-action cyclomatic gate")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    sources = sorted(path.relative_to(root) for path in (root / "model").rglob("*.sysml"))
    try:
        if not sources:
            raise RuntimeError("No SysML model files found.")
        with TemporaryDirectory(prefix="syseng-model-validation-") as directory:
            snapshot = Path(directory).resolve()
            for path in [*sources, CHECKS]:
                destination = snapshot / path
                destination.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(root / path, destination)
            model_files = [snapshot / path for path in sources]
            summary, problems = check_open_sysml(args.sysml, root, snapshot, model_files)
            if problems:
                print("\n".join(problems), file=sys.stderr)
                return 1
            print(summary, flush=True)
            graph = export_graph(args.sysml, root, snapshot, model_files)
            complexity_failures = 0 if args.cyclomatic else check_mci(root, snapshot)
            import_failures = check_imports(args.sysml, root, snapshot, model_files, graph)
            if args.cyclomatic:
                complexity_failures = report_complexity(graph)
            return int(bool(import_failures or complexity_failures))
    except (OSError, RuntimeError, subprocess.TimeoutExpired, ValueError, KeyError, TypeError) as error:
        print(f"error[model-validation]: {error}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
