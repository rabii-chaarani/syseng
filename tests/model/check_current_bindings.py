"""Report current lifecycle call sites against the installed Go tables.

Run from the repository root with pinned sysml and go on PATH. This diagnostic
supplies the current default gate. Owner test observations are separate from
table matches, deployed entry points and general guard feasibility.
"""

from collections import Counter, defaultdict
from functools import partial
import json
import os
from pathlib import Path
import re
import subprocess
import sys
from tempfile import TemporaryDirectory

import owner_evidence
import check_uc12_execution as uc12_execution
from check_owner_actions import assess_owners, CASES, OWNER_INPUTS, RECORDS
from check_traceability import action_package, model_digest, name, provider_sites, verification_packages
from check_uc01_final_contracts import compare, declaration
import check_uc12_contracts as uc12

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "planning"))
import go_compiler_binding_check as verifier
from go_compiler_action_bindings import route_bindings
from go_compiler_graphs import definitions, export_behaviors
from go_compiler_model import discover, export_model, resolve_connections, snapshot_model
from go_compiler_contracts import Catalog


SAVE = "SysengUC02Save::SaveAndReturn::saveCandidate"
SITES = tuple("SysengUC08Workflow::ExerciseScenarioWorkflow::" + operation for operation in
              ("readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario"))

HISTORY = "c7bb70e7712af755244af3d30b0e27f493878a6a824268c44610cdd4994a7a10"


CURRENT_MODEL = "14333fddf17fd249c97500979a5e8cf7f789878049681a92afbdaa040ca57ffa"
PROJECTIONS = {
    uc12.PUBLIC: "c9fa6b03844343c6e156cd092a32ff96e70a15ebd9cac131b149fcb9292704de",
    uc12.BROKER: "49b05be0b3ed0a8f116b8f0861f3e2246edbd9321005d0e227557c1cde683b91",
}


def require_snapshot(root, revision, sources):
    if model_digest(root, sources) != revision:
        raise ValueError("Model snapshot changed during verification")


def verify_projection(root, model, components, revision, base, go):
    catalog = Catalog(model, components, {}, resolve_connections(model, components))
    gofmt = go.with_name("gofmt")
    rendered = {"/".join(path): uc12.formatted(gofmt, text)
                for path, text in catalog.render(revision) if "/".join(path) in PROJECTIONS}
    if not any(name(e) == "SysengUC12Interface::ChangeImpactEvidenceDispatch::completedBaseScope"
               for e in model.elements.values()):
        raise ValueError("Missing UC12 specialized dispatch base scope")
    historical = json.loads(checked_bytes(root, verifier.MANIFEST, HISTORY))
    for path, expected in PROJECTIONS.items():
        prior = uc12.PUBLIC_BASE if path == uc12.PUBLIC else historical["files"][path]
        uc12.verify(gofmt, path, checked_bytes(root, path, expected).decode(), rendered[path], revision, prior)
    public = rendered[uc12.PUBLIC]
    if declaration(public, "ImpactPath") != declaration(verifier.read(root, uc12.IMPACT).decode(), "ImpactPath"):
        raise ValueError("The UC12 path type differs from its Code Evidence owner")
    owner = "src/Syseng/broker/designControl/contracts/types.gen.go"
    compare(public, verifier.read(root, uc12.PUBLIC).decode(),
            verifier.read(root, owner).decode(), base, revision)


def current_runtime(root, revision):
    # LC-237 reviewed this exact pair independently of historical generation.
    fingerprint, sources = verifier.runtime_inputs(root)
    if (revision, fingerprint) != (
        CURRENT_MODEL,
        "d8ff56d671c410f4a93d96946d53bc4dd91a668989d19c91b66cba55d9f675d5",
    ):
        raise ValueError("Unreviewed current model/runtime pair")
    return fingerprint, sources


def checked_bytes(root, path, expected):
    data = verifier.read(root, path)
    if data is None or verifier.digest(data) != expected:
        raise ValueError(f"Missing or changed evidence: {path}")
    return data


def installed(root):
    manifest = json.loads(checked_bytes(root, verifier.MANIFEST, HISTORY))
    for name, expected in manifest["files"].items():
        checked_bytes(root, name, PROJECTIONS.get(name, expected))
    generated = {p.relative_to(root).as_posix() for p in (root / "src").rglob("*.gen.go")}
    if generated - manifest["files"].keys():
        raise ValueError("Unreviewed generated Go files outside the installed inventory")
    rows = manifest["actionBindings"]
    sources, locations = {}, defaultdict(dict)
    for row in rows:
        table = row["table"]
        path = table["path"]
        if path in sources:
            continue
        owner = Path(path).parent.parent
        for file in (path, (owner / "behavior_program.gen.go").as_posix(),
                     (owner / "behavior_api.gen.go").as_posix()):
            if file not in sources:
                sources[file] = checked_bytes(root, file, manifest["files"][file]).decode()
        # Only parse the exact, digest-checked table literal format of this inventory.
        literal = re.search(rf"^const {table['symbol']} = `(.*?)`\n", sources[path], re.M | re.S)
        if not literal:
            raise ValueError(f"Missing table literal in {path}")
        key = json.loads(literal[1].replace('` + "`" + `', '`'))["name"]
        if key in locations[owner]:
            raise ValueError(f"Ambiguous table for {key}")
        locations[owner][key] = table
    verifier._validate_bindings(rows, sources)
    return rows, locations


def live_rows(model, components, graphs, locations):
    records = definitions(graphs)
    actions = {key: value for (kind, key), value in records.items() if kind == "actions"}
    if any(a["kind"] != "actionDef" for a in actions.values()):
        raise ValueError("Unassessed action alias in lifecycle export")
    tables = {"actions": actions, "aliases": {},
              "providers": [k for k, a in actions.items() if not a.get("nodes")],
              "machines": {k: v for (kind, k), v in records.items() if kind == "states"}}
    for component in components:
        # An absent table must remain visible as an unmatched current site.
        index = defaultdict(dict, locations.get(Path("src", *component.path), {}))
        for behavior in component.behaviors:
            if behavior.kind == "state":
                yield from route_bindings(model, component.occurrence, behavior, tables,
                                          index, index[behavior.qualified])


def by_site(rows):
    groups = defaultdict(list)
    for row in rows:
        key = (tuple(row["occurrence"]), row["route"], row["site"]["graph"],
               tuple(row["site"]["location"]), row["site"]["scope"])
        groups[key].append(row)
    return groups


def providers(rows):
    return Counter(row["site"]["scope"] for row in rows if row["kind"] == "provider-dispatch")


def assess(previous, current, actions, witnesses):
    old, live = by_site(previous), by_site(current)
    matched, differences = [], []
    for key in sorted(old.keys() | live.keys()):
        if old[key] == live[key]:
            matched.extend(live[key])
        else:
            differences.append({"installed": old[key], "current": live[key]})
    counts = [providers(rows) for rows in (previous, current, matched)]
    observed = []
    for sites, witness in witnesses:
        if all(count[site] == 1 for count in counts for site in sites):
            result = witness(matched)
            if result and tuple(result) != sites:
                raise ValueError("Unexpected callback witness")
            observed.extend(result)
    covered = {row["model"] for row in matched}
    return {"matchedRows": matched, "unmatchedSites": differences,
            "unmatchedActions": sorted(actions[k] for k in actions.keys() - covered),
            "witnessedCallbacks": sorted(observed),
            "unassessedCallbacks": sorted((counts[0].keys() | counts[1].keys()) - set(observed))}


def qualified_owners(evidence):
    # Only the reviewed UC01 operation witnesses apply to their current route.
    # The old UC12 caller cannot establish the enriched invocation.
    sites = sorted((package, case, *row) for (package, case), rows in CASES.items()
                   if package == RECORDS for row in rows)
    if verifier.digest(json.dumps(sites, separators=(",", ":")).encode()) != (
            "5433c7d8fe7c10638cdfb84550cf92e2321a33b00db0861c4c1572f952b72826"):
        raise ValueError("Unreviewed current owner operation or test selection")
    eligible = {action for _, _, action, _, _ in sites}
    result = {}
    for action, proof in evidence.items():
        if action in eligible:
            if proof["model"] in result:
                raise ValueError("Duplicate current owner action ID")
            result[proof["model"]] = action
    return result


def input_digest(root):
    files = [root / p for p in ("go.mod", "go.sum", verifier.MANIFEST, "planning/go_binding_parser.go.txt")]
    for directory, pattern in (("model", "*.sysml"), ("src", "*.go"), ("tests", "*.go"),
                               ("tests/model", "*.py"), ("tests/Syseng/broker/managed", "*.go.txt"), ("planning", "go_compiler*.py")):
        files.extend((root / directory).rglob(pattern))
    return verifier.digest(b"".join(p.relative_to(root).as_posix().encode() + b"\0" +
                            verifier.digest(p.read_bytes()).encode() for p in sorted(files)))


def run(root, scratch, *, go="go", sysml="sysml", snapshot=None):
    # Both entry points must exclude ambient Go overlays and workspaces.
    os.environ.update(GOENV="off", GOWORK="off", GOFLAGS="", GOTOOLCHAIN="local")
    go = verifier._executable(go, root)
    sysml = verifier._executable(sysml, root)
    before = input_digest(root)
    previous, locations = installed(root)
    manifest = json.loads(checked_bytes(root, verifier.MANIFEST, HISTORY))
    if (verifier._run([str(go), "version"], root) != manifest["go"]
            or verifier.digest(sysml.read_bytes()) != manifest["openSysML"]):
        raise ValueError("Expected the pinned Darwin arm64 Go and OpenSysML tools")
    revision, sources = snapshot if snapshot is not None else snapshot_model(scratch, root=root)
    require_snapshot(scratch, revision, sources)
    require_snapshot(root, revision, sorted((root / "model").rglob("*.sysml")))
    runtime_digest, runtime = current_runtime(root, revision)
    verifier._parse_runtime(go, root, runtime, scratch)
    model = export_model(str(sysml), scratch, sources)
    components = discover(model)
    verify_projection(root, model, components, revision, manifest["model"], go)
    graphs = export_behaviors(str(sysml), scratch, sources, model, components)
    current = list(live_rows(model, components, graphs, locations))
    packages = verification_packages(scratch, sources)
    actions = {key: name(e) for key, e in model.elements.items()
               if e["@type"] in {"ActionDefinition", "ActionUsage"} and e.get("sysx:sourceLine")
               and (e.get("declaredName") or e.get("declaredShortName"))
               and action_package(e) not in packages}
    if not actions or not current:
        raise ValueError("No current production actions or lifecycle routes")
    witnesses = [((SAVE,), partial(provider_sites, root, go, "UC02")),
                 (SITES, partial(provider_sites, root, go, "UC08"))]
    callbacks = {}
    for sites in (owner_evidence.EARLY, owner_evidence.FIRST, owner_evidence.DRAFT):
        witnesses.append((sites, partial(owner_evidence.verify_callbacks, root, str(go), callbacks, sites, sysml=sysml)))
    report = assess(previous, current, actions, witnesses)
    report["callbackEvidence"] = callbacks
    evidence = assess_owners(root, str(go), actions, report["unmatchedActions"], sysml=sysml)
    report["ownerInputs"] = OWNER_INPUTS
    owners = qualified_owners(evidence)
    typed, route = uc12_execution.verify(root, str(go), report, actions)
    report["legacyImpactOperations"] = {k: evidence[k] for k in typed}
    for action, proof in typed.items():
        if proof["model"] in owners:
            raise ValueError("Duplicate impact action credit")
        owners[proof["model"]] = action
    report["enrichedImpact"] = route
    report["ownerOperations"] = evidence | typed
    report["qualifiedOwners"] = owners
    report["unresolvedActions"] = sorted(set(report["unmatchedActions"]) - set(owners.values()))
    report["currentBindingCount"] = len({row["model"] for row in report["matchedRows"]} | owners.keys())
    report["branchLimits"] = {"settleReply": "Authorized terminal no-write reply only."}
    report["actionsWithoutOwnerEvidence"] = sorted(set(report["unmatchedActions"]) - report["ownerOperations"].keys())
    report["goBuild"] = json.loads(verifier._run(
        [str(go), "env", "-json", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOWORK"], root))
    report["reviewedRuntime"] = runtime_digest
    require_snapshot(scratch, revision, sources)
    if input_digest(root) != before or current_runtime(root, revision)[0] != runtime_digest:
        raise ValueError("Inputs changed during the binding audit")
    report.update(scope="Static table correspondence and scoped operation witnesses. No claim of deployed route or guard parity.",
                  model=revision, installedModel=manifest["model"], inputs=before,
                  go=manifest["go"], openSysML=manifest["openSysML"],
                  productionActions=len(actions), lifecycleGraphs=len(graphs),
                  matchedActionCount=len({r["model"] for r in report["matchedRows"]}))
    return report


def main():
    try:
        with TemporaryDirectory(prefix="syseng-current-bindings-") as directory:
            report = run(ROOT, Path(directory))
    except (OSError, KeyError, ValueError, TypeError, subprocess.SubprocessError) as error:
        print(f"Invalid binding evidence: {error}", file=sys.stderr)
        return 2
    print(json.dumps(report, indent=2))
    from check_traceability import current_gaps
    return int(bool(current_gaps(report)))


if __name__ == "__main__":
    sys.exit(main())
