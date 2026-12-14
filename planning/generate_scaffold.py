"""Generate a read-only syseng source and test scaffold from OpenSysML."""

import argparse
from collections import defaultdict
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
SUBJECT = "SysengSystem::Syseng"
sys.dont_write_bytecode = True
sys.path.insert(0, str(ROOT / "tests" / "model"))

from check_model import export_graph
from check_traceability import reference, references, requirement_targets
from check_uc01_workflow import invoke
from check_uc04_workflow import submission


def snapshot_model(destination, *, root=ROOT):
    sources = sorted((root / "model").rglob("*.sysml"))
    if not sources:
        raise ValueError("No SysML source files found.")
    digest = hashlib.sha256()
    snapshot = []
    for path in sources:
        relative = path.relative_to(root)
        data = path.read_bytes()
        target = destination / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)
        digest.update(relative.as_posix().encode() + b"\0" + hashlib.sha256(data).digest())
        snapshot.append(target)
    return digest.hexdigest(), snapshot


def component_paths(graph, owned):
    root, = (entry for entry in graph.values()
             if entry["@type"] == "PartDefinition" and entry.get("qualifiedName") == SUBJECT)
    placements = {}
    definitions = defaultdict(list)

    def visit(part, definition, parents, ancestry):
        name = part.get("declaredName") or ""
        if not re.fullmatch(r"[A-Za-z][A-Za-z0-9_]*", name):
            raise ValueError(f"Invalid component name for a directory: {name!r}")
        key = definition["@id"]
        path = (*parents, name)
        if key in ancestry or path in placements:
            raise ValueError(f"Ambiguous component ownership at {'/'.join(path)}")
        placements[path] = {
            "segments": list(path), "component": part["qualifiedName"],
            "definition": definition["qualifiedName"],
        }
        definitions[key].append(path)
        for usage in owned[key]:
            if usage["@type"] != "PartUsage" or not usage.get("isComposite") or not usage.get("sysx:sourceLine"):
                continue
            types = [graph[ref] for ref in references(usage, "definition") if ref in graph]
            local_parts = [t for t in types if t["@type"] == "PartDefinition"
                           and (t.get("qualifiedName") or "").startswith("Syseng")]
            if not local_parts and any(e["@type"] == "ExhibitStateUsage" for e in owned[usage["@id"]]):
                # The enclosing component owns the invocation's code and state.
                continue
            if len(local_parts) != 1:
                raise ValueError(f"Cannot resolve one component type for {usage['qualifiedName']}")
            visit(usage, local_parts[0], path, (*ancestry, key))

    visit(root, root, (), ())
    return placements, definitions


def generate_source_directories(sysml, model_files, placements):
    components = [(path[-1], path[:-1]) for path in sorted(placements)]
    fixture = f"""
package SysengScaffoldPreview {{
    private import SysengUC04Workflow::*;
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;

    calc def JoinPlacement {{
        in attribute segments : String[1..*] ordered nonunique;
        in attribute position : Integer;
        return attribute path : String =
            if position == segments->size() ? segments#(position)
            else segments#(position) + "/" + JoinPlacement(segments, position + 1);
    }}

    action run {{
        out attribute paths : String[*] ordered nonunique;
        out attribute blocker : String[0..1];
        first start;
        then action call : GenerateRepositoryScaffoldWorkflow {{
            in item :>> submitted = {submission(components)};
        }}
        then action inspect {{
            assign paths := call.scaffold.directories->collect {{
                in directory : DirectoryPlacement;
                JoinPlacement(directory.segments, 1)
            }};
            assign blocker := call.blocker;
        }}
        then done;
    }}
}}
"""
    report, = invoke(sysml, model_files, ["-action", "SysengScaffoldPreview::run"], fixture)
    result = {pin["name"]: json.loads(pin["value"]) for pin in report["values"]
              if pin["name"] in {"paths", "blocker"}}
    paths = [tuple(path.split("/")) for path in result["paths"]]
    if result["blocker"] or len(paths) != len(placements) or set(paths) != placements.keys():
        raise ValueError(f"UC04 returned unexpected placements: {result}")
    return [placements[path] for path in sorted(paths)]


def use_case_owners(graph, definitions):
    owners = {}
    for entry in graph.values():
        if entry["@type"] != "ExhibitStateUsage" or not entry.get("sysx:sourceLine"):
            continue
        invocation = graph[reference(entry, "owner")]
        paths = definitions.get(reference(invocation, "owner"), [])
        if not paths:
            continue
        lifecycle, = references(entry, "definition")
        lifecycle_name = graph[lifecycle]["qualifiedName"]
        match = re.match(r"Syseng(UC\d{2})Lifecycle::", lifecycle_name)
        if not match or len(paths) != 1 or match[1] in owners:
            raise ValueError(f"Ambiguous architecture owner for {lifecycle_name}")
        owners[match[1]] = paths[0]
    return owners


def verification_tests(graph, owners):
    cases = {key: item for key, item in graph.items()
             if item["@type"] in {"VerificationCaseDefinition", "VerificationCaseUsage"}
             and item.get("sysx:sourceLine") is not None
             and (item.get("declaredShortName") or "").startswith("VC-")}
    verifies = defaultdict(set)
    for edge in graph.values():
        if edge["@type"] != "RequirementVerificationMembership":
            continue
        owner = reference(edge, "owner")
        while owner in graph and owner not in cases:
            owner = reference(graph[owner], "owner")
        if owner in cases:
            verified = graph[reference(edge, "memberElement")]
            targets = requirement_targets(verified, graph)
            for target in targets:
                short_name = graph.get(target, {}).get("declaredShortName") or ""
                if not short_name.startswith("R-"):
                    raise ValueError(f"Unresolved requirement on {cases[owner]['declaredShortName']}")
                verifies[owner].add(short_name)

    tests = []
    seen = set()
    for key, case in sorted(cases.items(), key=lambda entry: entry[1]["declaredShortName"]):
        case_id = case["declaredShortName"]
        match = re.fullmatch(r"VC-(UC\d{2})-[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*", case_id)
        if not match or match[1] not in owners or case_id in seen or not verifies[key]:
            raise ValueError(f"Missing owner or verify links, or non-unique case ID: {case_id}")
        use_case = match[1]
        seen.add(case_id)
        filename = case_id.lower().replace("-", "_") + "_test.go"
        tests.append({
            "id": case_id, "verificationCase": case["qualifiedName"], "useCase": use_case,
            "path": PurePosixPath("tests", *owners[use_case], use_case, filename).as_posix(),
            "verifies": sorted(verifies[key]),
        })
    if not tests:
        raise ValueError("No canonical verification cases found.")
    if len({test["path"].casefold() for test in tests}) != len(tests):
        raise ValueError("Verification cases produce duplicate Go test paths.")
    return tests


def generate(sysml):
    with TemporaryDirectory(prefix="syseng-scaffold-model-") as directory:
        snapshot = Path(directory).resolve()
        revision, files = snapshot_model(snapshot)
        graph = {entry["@id"]: entry for entry in export_graph(sysml, snapshot, snapshot, files)}
        owned = defaultdict(list)
        for entry in graph.values():
            owner = reference(entry, "owner")
            if owner is not None:
                owned[owner].append(entry)
        placements, definitions = component_paths(graph, owned)
        directories = generate_source_directories(sysml, files, placements)
        tests = verification_tests(graph, use_case_owners(graph, definitions))
    test_directories = {parent.parts[1:] for test in tests for parent in PurePosixPath(test["path"]).parents
                        if len(parent.parts) > 1}
    return {
        "modelRevision": revision, "subject": SUBJECT, "target": "src", "directories": directories,
        "testTarget": "tests", "testDirectories": [{"segments": path} for path in sorted(test_directories)],
        "verificationTests": tests,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("manifest", type=Path, help="Path to a new scaffold preview JSON file.")
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable.")
    args = parser.parse_args()
    try:
        preview = generate(args.sysml)
        with args.manifest.open("x") as file:
            json.dump(preview, file, indent=2)
            file.write("\n")
    except (OSError, RuntimeError, ValueError, subprocess.TimeoutExpired) as error:
        parser.exit(1, f"Scaffold: {error}\n")
    print(f"{len(preview['directories'])} source directories, {len(preview['testDirectories'])} "
          f"test directories, {len(preview['verificationTests'])} planned verification tests.")
    print(args.manifest.resolve())


if __name__ == "__main__":
    main()

