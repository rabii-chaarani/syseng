"""Find Go test placements from the model's verification and satisfaction links."""

from collections import defaultdict
from dataclasses import dataclass
import re

from generate_scaffold import requirement_targets
from go_compiler_contracts import common_owner
from go_compiler_graphs import ancestry
from go_compiler_model import refs
from go_compiler_tables import component_tables, type_name


@dataclass(frozen=True)
class Case:
    id: str
    model: str
    requirements: tuple
    procedure: str
    owner: tuple
    path: tuple


def verification_cases(model, executable, graphs):
    cases = {
        key: node for key, node in model.elements.items()
        if node["@type"] in {"VerificationCaseDefinition", "VerificationCaseUsage"}
        and node.get("sysx:sourceLine") and (node.get("declaredShortName") or "").startswith("VC-")
    }
    scopes, behavior_owners = defaultdict(set), defaultdict(set)
    for component in executable.architecture:
        if component.behaviors:
            tables, _ = component_tables(model, executable, graphs, component)
            for name in (*tables["actions"], *tables["machines"],
                         *(type_name(model, binding.definition) for binding in component.behaviors)):
                scopes[name.rsplit("::", 1)[0]].add(component.path)
                behavior_owners[name].add(component.path)

    verifiers, satisfiers, procedures = defaultdict(set), defaultdict(set), defaultdict(set)
    for node in model.elements.values():
        kind = node["@type"]
        if kind == "RequirementVerificationMembership":
            owner = next((member["@id"] for member in ancestry(model, node) if member["@id"] in cases), None)
            if owner is not None:
                verified, = refs(node, "memberElement")
                verifiers[owner].update(requirement_targets(model.elements[verified], model.elements))
        elif kind == "SatisfyRequirementUsage" and node.get("isNegated") is False:
            for subject in refs(node, "subject"):
                qualified = model.elements[subject].get("qualifiedName") or ""
                for target in requirement_targets(node, model.elements):
                    satisfiers[target].update(scopes[qualified.rsplit("::", 1)[0]])
        elif kind == "Dependency":
            for case_id in set(refs(node, "client")).intersection(cases):
                for supplier in refs(node, "supplier"):
                    if model.elements.get(supplier, {}).get("@type") == "AnalysisCaseDefinition":
                        procedures[case_id].add(supplier)

    result, filenames = [], set()
    for key, case in sorted(cases.items(), key=lambda pair: pair[1]["declaredShortName"]):
        name = case["declaredShortName"]
        if not re.fullmatch(r"VC-(?:[A-Za-z0-9]+-)*[A-Za-z0-9]+", name):
            raise ValueError(f"Invalid verification case identifier {name!r}")
        targets = verifiers[key]
        if not targets:
            raise ValueError(f"{name}: no verified requirement")
        owners = {path for target in targets for path in satisfiers[target]}
        if not owners:
            pending, visited = list(procedures[key]), set()
            while pending:
                current = pending.pop()
                if current in visited or current not in model.elements:
                    continue
                visited.add(current)
                node = model.elements[current]
                qualified = node.get("qualifiedName")
                if qualified in behavior_owners:
                    owners.update(behavior_owners[qualified])
                    continue
                pending.extend(child["@id"] for child in model.members(node)
                               if child["@type"] in {"ActionUsage", "PerformActionUsage", "PartUsage",
                                                      "ExhibitStateUsage", "StateUsage"})
                pending.extend(refs(node, "definition"))
        if not owners:
            # An end-to-end case may have a system subject and no leaf satisfier.
            subjects = {target for member in refs(case, "ownedMembership")
                        if model.elements[member]["@type"] == "SubjectMembership"
                        for subject in refs(model.elements[member], "memberElement")
                        for target in refs(model.elements[subject], "definition")}
            owners = {component.path for component in executable.architecture if component.definition in subjects}
        if not owners:
            raise ValueError(f"{name}: no architecture owner for its verification case")
        owner = common_owner(owners)
        family = name.split("-")[1]
        suffix = "_modeled_replay_test.go" if name == "VC-UC05-03" else "_test.go"
        filename = name.replace("-", "_").lower() + suffix
        path = ("tests", *owner, family, filename)
        if path in filenames or len(procedures[key]) > 1:
            raise ValueError(f"{name}: ambiguous test placement or modeled procedure")
        filenames.add(path)
        requirements = tuple(sorted(model.elements[target].get("declaredShortName") or target for target in targets))
        result.append(Case(name, key, requirements, next(iter(procedures[key]), ""), owner, path))
    return tuple(result)
