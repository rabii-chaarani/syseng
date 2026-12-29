"""Audit traceability across the authored SysML model using OpenSysML API JSON."""

import argparse
from hashlib import sha256
import json
from collections import defaultdict
from pathlib import Path
import re
import subprocess
import sys
from tempfile import TemporaryDirectory

PR1_DISPOSITION_SHA256 = "ea505cc09b982643684140ba6fdae13707e771aded2fa373eab4efcb2147e74f"


def provider_sites(root, go, owner, rows):
    run = subprocess.run([str(go), "run", "./tests/model/providercheck", owner, str(go)],
                         cwd=root, input=json.dumps(rows), text=True, capture_output=True, timeout=300)
    if run.returncode:
        raise ValueError(run.stderr.strip())
    sites = json.loads(run.stdout)
    if not isinstance(sites, list) or not all(isinstance(site, str) for site in sites):
        raise ValueError("Invalid provider witness response")
    return tuple(sites)


def reference(element, field):
    return (element.get(field) or {}).get("@id")


def references(element, field):
    return {value["@id"] for value in element.get(field, [])}


def name(element):
    return element.get("qualifiedName") or element.get("declaredName") or element["@id"]


def label(element):
    short_name = element.get("declaredShortName")
    return f"{short_name} {name(element)}" if short_name else name(element)


def upstream(element_id, dependencies):
    reached = set()
    pending = list(dependencies[element_id])
    while pending:
        target = pending.pop()
        if target not in reached:
            reached.add(target)
            pending.extend(dependencies[target] - reached)
    return reached


def requirement_targets(element, graph):
    subsetting = graph.get(reference(element, "ownedReferenceSubsetting"), {})
    target = reference(subsetting, "referencedFeature")
    return {target} if target else references(element, "type")


def model_digest(root, model_sources):
    digest = sha256()
    for path in sorted(model_sources):
        digest.update(path.relative_to(root).as_posix().encode() + b"\0")
        digest.update(sha256(path.read_bytes()).digest())
    return digest.hexdigest()


def load_pr1_disposition(path):
    data = Path(path).read_bytes()
    if sha256(data).hexdigest() != PR1_DISPOSITION_SHA256:
        raise ValueError("The PR #1 disposition does not match the reviewed disposition bytes.")
    return json.loads(data)


def pr1_baseline_identity_matches(model_sha256, metadata, approved_sha256):
    return (isinstance(metadata, dict) and model_sha256 == approved_sha256
            and metadata.get("approvedModelSha256") == approved_sha256)


def verification_packages(root, model_sources, source_root="model/verification"):
    package_sources = defaultdict(set)
    declaration = re.compile(r"^\s*package\s+([A-Za-z_]\w*)\s*\{", re.MULTILINE)
    verification_root = root / source_root
    for path in model_sources:
        for package in declaration.findall(path.read_text(encoding="utf-8")):
            package_sources[package].add(path)
    return {
        package for package, paths in package_sources.items()
        if all(path.is_relative_to(verification_root) for path in paths)
    }


def action_package(element):
    qualified_name = element.get("qualifiedName")
    return qualified_name.split("::", 1)[0] if qualified_name else None


def binding_findings(actions, bindings, verification_package_names, pr1_metadata=None, model_sha256=None,
                     concrete_provider_sites=(), owner_bindings=None):
    findings = []
    rows = bindings or []
    action_ids = set(actions)
    bound_ids = {row["model"] for row in rows}
    verification_ids = {
        key for key, element in actions.items()
        if action_package(element) in verification_package_names
    }
    production_ids = action_ids - verification_ids
    stale_ids = bound_ids - action_ids
    provider_rows = [row for row in rows if row.get("kind") == "provider-dispatch"]
    unknown_rows = [row for row in rows if row.get("kind") not in ("interpreted", "provider-dispatch")]
    print(f"Production action bindings: {len(bound_ids & production_ids)}/{len(production_ids)} distinct actions from {len(rows)} Go rows.")
    print(f"Verification-only actions: {len(verification_ids)} in packages declared only under model/verification/.")

    if stale_ids:
        findings.append(f"Go action evidence refers to {len(stale_ids)} stale model action ID(s).")
    if unknown_rows:
        findings.append(f"Go action evidence has {len(unknown_rows)} row(s) with an unsupported binding kind.")
    if bound_ids & verification_ids:
        findings.append(f"{len(bound_ids & verification_ids)} verification-only action(s) have a production Go binding.")

    product_missing = production_ids - bound_ids
    if owner_bindings:
        if (not use_current_evidence(model_sha256, pr1_metadata is not None)
                or not owner_bindings.keys() <= product_missing
                or any(name(actions[k]) != value for k, value in owner_bindings.items())):
            findings.append("Invalid current owner binding identity or revision.")
        else:
            product_missing.difference_update(owner_bindings)
            print(f"Current implementation bindings: {len(production_ids - product_missing)}/{len(production_ids)} "
                  f"including {len(owner_bindings)} reviewed owner operations.")
    if pr1_metadata is None:
        if product_missing:
            names = sorted(name(actions[key]) for key in product_missing)
            findings.append(f"{len(product_missing)} production action(s) have no verified Go binding: {', '.join(names)}.")
        scopes = sorted(row["site"]["scope"] for row in provider_rows
                        if row["site"]["scope"] not in concrete_provider_sites)
        if concrete_provider_sites:
            for site in sorted(concrete_provider_sites):
                print(f"Verified concrete provider binding: {site}.")
        if scopes:
            findings.append(f"{len(scopes)} provider-dispatch site(s) lack concrete callback bindings: {', '.join(scopes)}.")
        return findings

    expected = pr1_metadata["expectedEvidence"]
    verification_disposition = pr1_metadata["verificationOnlyDisposition"]
    if verification_disposition["sourceRoot"] != "model/verification":
        findings.append("The PR #1 verification-only disposition must remain scoped to model/verification.")
    if verification_disposition["expectedMissingActions"] != expected["verificationOnlyActions"]:
        findings.append("The PR #1 verification-only action count is inconsistent.")
    if verification_disposition["productionBindingsAllowed"] is not False:
        findings.append("The PR #1 verification-only disposition cannot allow production bindings.")
    if model_sha256 != pr1_metadata["approvedModelSha256"]:
        findings.append("The PR #1 disposition does not apply: the current model SHA-256 differs from its approved snapshot.")
    if len(actions) != expected["authoredActions"]:
        findings.append(f"Expected {expected['authoredActions']} authored actions; found {len(actions)}.")
    if len(verification_ids) != expected["verificationOnlyActions"]:
        findings.append(f"Expected {expected['verificationOnlyActions']} verification-only actions; found {len(verification_ids)}.")
    if len(production_ids) != expected["productionActions"]:
        findings.append(f"Expected {expected['productionActions']} production actions; found {len(production_ids)}.")
    if len(rows) != expected["bindingRows"]:
        findings.append(f"Expected {expected['bindingRows']} verified Go binding rows; found {len(rows)}.")
    for kind, key in (("interpreted", "interpretedRows"), ("provider-dispatch", "providerDispatchRows")):
        count = sum(row.get("kind") == kind for row in rows)
        if count != expected[key]:
            findings.append(f"Expected {expected[key]} {kind} rows; found {count}.")
    covered_count = len(bound_ids & production_ids)
    if covered_count != expected["distinctBoundProductionActions"]:
        findings.append(f"Expected {expected['distinctBoundProductionActions']} distinct bound production actions; found {covered_count}.")

    allowed_names = set(pr1_metadata["approvedMissingActions"])
    missing_names = {actions[key].get("qualifiedName") for key in product_missing}
    if missing_names != allowed_names or None in missing_names:
        unexpected = sorted(str(value) for value in missing_names ^ allowed_names)
        findings.append(f"Production action gaps differ from the approved PR #1 set: {', '.join(unexpected)}.")

    expected_sites = pr1_metadata["providerDispatchDeferrals"]
    actual_deferrals = [
        (row["site"]["scope"], actions.get(row["model"], {}).get("qualifiedName"))
        for row in provider_rows
    ]
    approved_deferrals = [(item["siteScope"], item["modelElement"]) for item in expected_sites]
    if sorted(actual_deferrals) != sorted(approved_deferrals):
        findings.append("Provider-dispatch sites or modeled callback elements differ from the approved PR #1 deferrals.")
    target_symbol = pr1_metadata["providerDispatchTargetSymbol"]
    if any(row["target"]["symbol"] != target_symbol for row in provider_rows):
        findings.append("A provider-dispatch target differs from the approved PR #1 deferral.")
    return findings


def audit(graph, source_files, action_bindings=None, model_sources=(), root=None,
          pr1_metadata=None, model_sha256=None, model_root=None, concrete_provider_sites=(), owner_bindings=None):
    def authored(*types):
        return {
            key: element for key, element in graph.items()
            if element["@type"] in types and element.get("sysx:sourceLine") is not None
        }

    needs = authored("ConcernDefinition", "ConcernUsage")
    use_cases = authored("UseCaseDefinition", "UseCaseUsage")
    cases = authored("VerificationCaseDefinition", "VerificationCaseUsage")
    requirements = {
        key: element for key, element in authored("RequirementUsage", "RequirementDefinition").items()
        if graph.get(reference(element, "owningMembership"), {}).get("@type")
        not in ("ObjectiveMembership", "RequirementVerificationMembership")
    }
    actions = {
        key: element for key, element in authored("ActionDefinition", "ActionUsage").items()
        if element.get("declaredName") or element.get("declaredShortName")
    }

    upstream_elements = needs.keys() | use_cases.keys() | requirements.keys()
    dependencies = defaultdict(set)
    satisfiers = defaultdict(set)
    verifiers = defaultdict(set)
    for element in graph.values():
        kind = element["@type"]
        if kind == "Dependency":
            for client in references(element, "client") & upstream_elements:
                dependencies[client].update(references(element, "supplier") & upstream_elements)
        elif kind == "SatisfyRequirementUsage" and element.get("isNegated") is False:
            subject = reference(element, "subject")
            if subject is None and all(
                graph[member]["@type"] != "SubjectMembership"
                for member in references(element, "ownedMembership")
            ):
                owner = reference(element, "owner")
                if graph.get(owner, {}).get("@type", "").endswith(("Definition", "Usage")):
                    subject = owner
            if subject in graph:
                for target in requirement_targets(element, graph) & requirements.keys():
                    satisfiers[target].add(subject)
        elif kind == "RequirementVerificationMembership":
            verified = graph[reference(element, "memberElement")]
            owner = reference(element, "owner")
            while owner in graph and owner not in cases:
                owner = reference(graph[owner], "owner")
            if owner in cases:
                for target in requirement_targets(verified, graph) & requirements.keys():
                    verifiers[target].add(owner)

    requirement_paths = {key: upstream(key, dependencies) for key in requirements}
    covered_upstream = set().union(*requirement_paths.values())
    linked_cases = set().union(*verifiers.values())
    gaps = []

    def coverage(title, elements, covered, missing):
        print(f"{title}: {len(elements.keys() & covered)}/{len(elements)}")
        for key, element in elements.items():
            if key not in covered:
                gaps.append(f"{label(element)} has no {missing}.")

    coverage("Needs linked to requirements", needs, covered_upstream, "requirement trace")
    coverage("Use cases linked to needs", use_cases,
             {key for key in use_cases if upstream(key, dependencies) & needs.keys()}, "need trace")
    coverage("Use cases linked to requirements", use_cases, covered_upstream, "requirement trace")
    coverage("Requirements linked to needs", requirements,
             {key for key, path in requirement_paths.items() if path & needs.keys()}, "need trace")
    coverage("Requirements linked to a design satisfier", requirements, satisfiers.keys(), "positive satisfaction link")
    coverage("Requirements linked to verification", requirements, verifiers.keys(), "verification link")
    coverage("Verification cases linked to requirements", cases, linked_cases, "verified requirement")
    print(f"Implementation inventory: {len(actions)} named model actions, {len(source_files)} files under src/.")
    if action_bindings is None:
        gaps.append("Go action binding evidence was not supplied.")
    else:
        root = root or Path(__file__).resolve().parents[2]
        source_root = "model/verification"
        if pr1_metadata is not None:
            source_root = pr1_metadata["verificationOnlyDisposition"]["sourceRoot"]
        verification_owned = verification_packages(model_root or root, model_sources, source_root)
        gaps.extend(binding_findings(actions, action_bindings, verification_owned, pr1_metadata,
                                     model_sha256, concrete_provider_sites, owner_bindings))

    if gaps:
        print(f"\nOpen traceability findings: {len(gaps)}")
        for finding in gaps:
            print(f"- {finding}")
    elif pr1_metadata is not None:
        print("PR #1 BIND-2 scoped disposition: PASS. The default full product gate remains open.")
    return 1 if gaps else 0


def use_current_evidence(revision, pr1_baseline):
    if pr1_baseline:
        return False
    from check_current_bindings import CURRENT_MODEL
    return revision == CURRENT_MODEL


SITE_SIGNATURE = "2dd7084d9099498ff5f46f03f8cd5ff97d21a6f1966e596fa74f29d06714eced"


def signature(groups):
    return sha256(json.dumps(groups, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def current_gaps(report):
    gaps = []
    if report["unmatchedSites"]:
        sites = report["unmatchedSites"]
        receipt = report.get("enrichedImpact", {})
        if (signature(sites) != SITE_SIGNATURE or receipt.get("siteDigest") != SITE_SIGNATURE
                or receipt.get("sites") != [signature(group) for group in sites]):
            gaps.append(f"{len(sites)} lifecycle sites lack current execution evidence.")
    if report["unassessedCallbacks"]:
        gaps.append(f'{len(report["unassessedCallbacks"])} provider callbacks lack execution evidence.')
    missing = report.get("unresolvedActions", report["unmatchedActions"])
    if missing:
        gaps.append(f'{len(missing)} production actions lack current binding evidence.')
    return gaps


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable")
    parser.add_argument("--go", default="go", help="Pinned Go executable used to verify generated bindings")
    parser.add_argument("--pr1-baseline", action="store_true", help="apply the approved PR #1/dev-only binding disposition")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    sources = sorted((root / "model").rglob("*.sysml"))
    if not sources:
        print("No SysML model files found.", file=sys.stderr)
        return 2
    if str(root / "planning") not in sys.path:
        sys.path.insert(0, str(root / "planning"))
    from go_compiler_model import snapshot_model

    with TemporaryDirectory(prefix="syseng-traceability-") as directory:
        scratch = Path(directory)
        model_root = scratch / "snapshot"
        try:
            current_model_sha256, sources = snapshot_model(model_root, root=root)
            output = scratch / "model.json"
            subprocess.run(
                [args.sysml, "-no-record-cache", "-convert", "api-json", "-o", str(output),
                 *map(str, sources)], cwd=root, capture_output=True, text=True, check=True,
            )
            graph = {element["@id"]: element for element in json.loads(output.read_text())}
        except subprocess.CalledProcessError as error:
            print((error.stdout + error.stderr).strip(), file=sys.stderr)
            return 2
        except (OSError, ValueError, KeyError) as error:
            print(f"Could not read the resolved model: {error}", file=sys.stderr)
            return 2
        if not graph:
            print("OpenSysML exported an empty model.", file=sys.stderr)
            return 2
        pr1_metadata = None
        if args.pr1_baseline:
            try:
                pr1_metadata = load_pr1_disposition(
                    root / "docs" / "pr1-action-binding-dispositions.json",
                )
            except (OSError, ValueError) as error:
                print(f"Could not verify the PR #1 disposition: {error}", file=sys.stderr)
                return 2
        try:
            from go_compiler_binding_check import PR1_BASELINE_MODEL_SHA256, audit_go_bindings
            if args.pr1_baseline and not pr1_baseline_identity_matches(
                    current_model_sha256, pr1_metadata, PR1_BASELINE_MODEL_SHA256):
                print("The PR #1 disposition applies only to its exact approved model and disposition hashes.", file=sys.stderr)
                return 2
            current = None
            if use_current_evidence(current_model_sha256, args.pr1_baseline):
                from check_current_bindings import run
                current = run(root, model_root, go=args.go, sysml=args.sysml,
                              snapshot=(current_model_sha256, sources))
                action_bindings = current["matchedRows"]
                concrete_sites = tuple(current["witnessedCallbacks"])
            else:
                action_bindings = audit_go_bindings(
                    root, args.sysml, args.go, pr1_baseline=args.pr1_baseline,
                    required_model_sha256=current_model_sha256,
                )
                concrete_sites = ()
                if not args.pr1_baseline:
                    concrete_sites = (provider_sites(root, args.go, "UC08", action_bindings)
                                      + provider_sites(root, args.go, "UC02", action_bindings))
                    observed_model_sha256, _ = snapshot_model(scratch / "witness-model", root=root)
                    if observed_model_sha256 != current_model_sha256:
                        raise ValueError("The model changed during traceability verification")
        except (ImportError, OSError, ValueError, KeyError, TypeError, subprocess.SubprocessError) as error:
            print(f"Could not verify Go action binding evidence: {error}", file=sys.stderr)
            return 2
        sources_under_src = [path for path in (root / "src").rglob("*")
                             if path.is_file() and path.name != ".gitkeep"]
        print(f"Whole-model traceability audit of {len(sources)} SysML files")
        result = audit(graph, sources_under_src, action_bindings, sources, root,
                       pr1_metadata, current_model_sha256, model_root=model_root,
                       concrete_provider_sites=concrete_sites,
                       **({"owner_bindings": current["qualifiedOwners"]} if current is not None else {}))
        if current is not None:
            print(f'Current evidence for {current["model"]}, runtime {current["reviewedRuntime"]}')
            print(f'Handwritten owner operations exercised: {len(current["ownerOperations"])} '
                  f'of {len(current["unmatchedActions"])} outside the installed tables.')
            print(f'Installed inventory differences: {len(current["unmatchedSites"])} lifecycle sites, '
                  f'{len(current["unmatchedActions"])} absent actions.')
            print(f'Enriched UC12 occurrence groups witnessed: {len(current["enrichedImpact"]["sites"])}.')
            for action, limit in current["branchLimits"].items():
                print(f"  {action}: {limit}")
            for action in current["actionsWithoutOwnerEvidence"]:
                print(f"  No separate execution witness: {action}")
            for gap in current_gaps(current):
                print(f"- {gap}")
                result = 1
        return result


if __name__ == "__main__":
    sys.exit(main())
