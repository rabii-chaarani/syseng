"""Audit traceability across the authored SysML model using OpenSysML API JSON."""

import argparse
import json
from collections import defaultdict
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory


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


def audit(graph, source_files):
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
    if actions and not source_files:
        gaps.append("Implementation traceability is open. src/ has no implementation sources, and the model has no approved action-to-function binding format.")
    elif actions or source_files:
        gaps.append("Implementation traceability is unassessed. The model has no approved action-to-function binding format.")

    if gaps:
        print(f"\nOpen traceability findings: {len(gaps)}")
        for finding in gaps:
            print(f"- {finding}")
    return 1 if gaps else 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    sources = sorted((root / "model").rglob("*.sysml"))
    if not sources:
        print("No SysML model files found.", file=sys.stderr)
        return 2
    with TemporaryDirectory(prefix="syseng-traceability-") as directory:
        output = Path(directory) / "model.json"
        try:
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
    sources_under_src = [path for path in (root / "src").rglob("*")
                         if path.is_file() and path.name != ".gitkeep"]
    print(f"Whole-model traceability audit of {len(sources)} SysML files")
    return audit(graph, sources_under_src)


if __name__ == "__main__":
    sys.exit(main())
