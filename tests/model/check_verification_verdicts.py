"""Check the eleven modeled verification verdicts with controlled observations."""

import json
from pathlib import Path
from subprocess import CompletedProcess
from unittest.mock import patch

from check_uc01_workflow import Fixture, invoke
from check_uc02_workflow import seq


MODEL = Path(__file__).resolve().parents[2] / "model"
SYSTEM = "SysengSystem::Syseng"
FIXTURE = "Stage9VerdictFixture"


def fixture_source(fixture):
    return "\n".join([
        f"package {FIXTURE} {{",
        "private import SysengSystem::Syseng;",
        "private import SysengApprovalEvidence::*;",
        "private import SysengUC03Verification::*;",
        "part system : Syseng;",
        *fixture.blocks,
        "}",
    ])


def qualified(object_name):
    return f"{FIXTURE}::{object_name}"


def exercise(case_id, name, controls, fixture=None, objects=()):
    use_case = case_id.split("-")[1]
    case = f"Syseng{use_case}Verification::{name}"
    subject = qualified("system") if fixture is not None else SYSTEM
    flags = ["-instantiate", subject]
    for object_name in objects:
        flags.extend(("-instantiate", qualified(object_name)))
    source = fixture_source(fixture) if fixture is not None else ""
    for control, arguments, verdict in controls:
        call = f"{case}({arguments}) {subject}"
        check, = invoke("sysml", [MODEL], [*flags, "-analysis", call], source,
                        expected_verdict=(case, verdict))
        print(f"{case_id} {control}: {check['status']}, {verdict}")


def check_approval_validation():
    fixture = Fixture()
    rule = "componentDependencyCycle"
    elements = ["ComponentA", "ComponentB"]
    finding = fixture.obj("finding", "ValidationFinding",
                          {"rule": rule, "affectedElements": elements}, kind="part")
    failing = fixture.event("failing", "original", False, [finding], 1)
    corrected = fixture.event("corrected", "corrected", True, sequence=3)
    blocked = fixture.obj("blocked", "DraftApprovalState",
                          {"draftFingerprint": "original", "sequence": 2, "approvalAvailable": False},
                          {"displayedFindings": [finding]}, kind="part")
    ready = fixture.obj("ready", "DraftApprovalState",
                        {"draftFingerprint": "corrected", "sequence": 5, "approvalAvailable": True},
                        kind="part")
    offered = fixture.obj("offered", "DraftApprovalRequest",
                          {"draftFingerprint": "corrected", "sequence": 4}, kind="part")
    arguments = (f'"original", "corrected", {{rule}}, {seq(map(json.dumps, elements))}, '
                 f'{seq(map(qualified, (failing, corrected)))}, {seq(map(qualified, (blocked, ready)))}, '
                 f'{seq([qualified(offered)])}')
    exercise("VC-UC01-05", "VerifyValidationBeforeApproval", (
        ("ordered observed validation and offer", "true, " + arguments.format(rule=json.dumps(rule)), "pass"),
        ("wrong expected rule", "true, " + arguments.format(rule='"componentMissingRequiredApi"'), "fail"),
        ("capture incomplete", "false, " + arguments.format(rule=json.dumps(rule)), "inconclusive"),
    ), fixture, (finding, failing, corrected, blocked, ready, offered))


def check_component_observations():
    fixture = Fixture()
    objects = []

    def membership(name, entries):
        objects.append(fixture.obj(name, "MembershipObservation", {"entries": entries}))
        return name

    def category(label, expected, observed):
        return (f"new SysengUC03Verification::CategoryObservation(category={json.dumps(label)}, "
                f"expectedMembership={qualified(expected)}, observedMembership={qualified(observed)}, "
                "presentInResponse=true)")

    categories = []
    for name, label, entries in (
        ("folders", "folders", ["src", "tests"]), ("modules", "modules", ["Core"]),
        ("parts", "internal parts", ["Worker"]), ("interfaces", "interfaces", []),
        ("dependencies", "dependencies", ["Base"]),
    ):
        expected = membership(name + "Expected", entries)
        actual = membership(name + "Observed", entries)
        categories.append(category(label, expected, actual))
    removed = membership("removed", ["src"])
    repository_only = membership("repositoryOnly", ["Legacy"])
    missing_folder = category("folders", "foldersExpected", removed)
    legacy_module = category("modules", "modulesExpected", repository_only)
    expected_gap = membership("expectedGap", ["folders", "dependencies"])
    observed_gap = membership("observedGap", ["folders", "dependencies"])
    missing_gap = membership("missingGap", ["folders"])

    exercise("VC-UC03-01", "VerifyReturnedComponentStructure", (
        ("exact five memberships", "true, true, " + seq(categories), "pass"),
        ("removed expected folder", "true, true, " + seq([missing_folder, *categories[1:]]), "fail"),
        ("repository membership substituted",
         "true, true, " + seq([categories[0], legacy_module, *categories[2:]]), "fail"),
        ("missing category capture", "true, true, " + seq(categories[:-1]), "inconclusive"),
    ), fixture, objects)

    reason = '"unresolved categories"'
    blocked = f"true, {reason}, {reason}, {qualified(expected_gap)}"
    exercise("VC-UC03-02", "VerifyBlockedGenerationReport", (
        ("failure report only", f"{blocked}, {qualified(observed_gap)}, true, false", "pass"),
        ("omitted unresolved item", f"{blocked}, {qualified(missing_gap)}, true, false", "fail"),
        ("unresolved category rendered as empty structure", f"{blocked}, {qualified(observed_gap)}, true, true", "fail"),
        ("missing observed reasons and items", f"true, {reason}, (), {qualified(expected_gap)}, (), true, false",
         "inconclusive"),
    ), fixture, objects)


def check_boolean_observations():
    exercise("VC-UC03-03", "VerifyGenerationIsReadOnly", (
        ("outcome and zero writes", "true, true, false, false", "pass"),
        ("working model write", "true, true, true, false", "fail"),
        ("source repository write", "true, true, false, true", "fail"),
        ("wrong request outcome", "true, false, false, false", "fail"),
        ("incomplete write capture", "false, true, false, false", "inconclusive"),
    ))
    exercise("VC-UC03-04", "VerifyRetryUsesNewSubmission", (
        ("current request reply matches", "true, true, true", "pass"),
        ("old reply substituted", "true, true, false", "fail"),
        ("initial failure mismatch", "true, false, true", "fail"),
        ("incomplete retry capture", "false, true, true", "inconclusive"),
    ))
    for case_id, name, criteria in (
        ("VC-UC11-01", "VerifyChangedFileTestSelections", ("update list", "run list", "basis")),
        ("VC-UC11-02", "VerifyTestSelectionGapsAndRetention", ("gaps", "actions and bases", "clarified reply")),
        ("VC-UC12-01", "VerifyChangeImpactAndDependencyPaths", ("direct impacts", "downstream impacts", "paths")),
        ("VC-UC12-02", "VerifyImpactGapsAndRetention", ("gaps", "impacts", "paths", "clarified reply")),
        ("VC-UC13-01", "VerifyExactEditTargetsBeforeSourceAccess", ("exact targets", "order", "locations")),
        ("VC-UC13-02", "VerifyIncompleteEditTargetsBeforeSourceAccess",
         ("gaps and status", "exact claims", "order", "clarified reply")),
    ):
        full = ["true"] * (1 + len(criteria))
        controls = [("all criteria observed", ", ".join(full), "pass")]
        for index, criterion in enumerate(criteria, 1):
            adverse = [*full]
            adverse[index] = "false"
            controls.append((f"{criterion} mismatch", ", ".join(adverse), "fail"))
        controls.append(("required observation absent", ", ".join([*full[:-1], "()"]), "inconclusive"))
        exercise(case_id, name, controls)


def check_runner_rejections():
    case = "SysengUC03Verification::VerifyGenerationIsReadOnly"
    check = {"subject": f"{case}(true, true, false, false)", "status": "holds",
             "values": [{"name": "verdict", "value": "[VerdictKind::pass]"}]}
    empty = {"exit": 0, "checks": []}
    success = {"exit": 0, "checks": [check]}
    for label, report, exit_code in (
        ("missing report", empty, 0),
        ("unexpected diagnostic", {**success, "diagnostics": [{"message": "unexpected warning"}]}, 0),
        ("unexpected error", {**success, "errors": ["solver error"]}, 0),
        ("wrong case", {**success, "checks": [{**check, "subject": "OtherCase()"}]}, 0),
        ("wrong solver status", {**success, "checks": [{**check, "status": "unresolved"}]}, 0),
        ("wrong process exit", success, 2),
        ("wrong report exit", {**success, "exit": 2}, 0),
        ("wrong verdict", {**success, "checks": [{**check, "values": [
            {"name": "verdict", "value": "[VerdictKind::fail]"},
        ]}]}, 0),
    ):
        result = CompletedProcess([], exit_code, json.dumps(report), "")
        with patch("check_uc01_workflow.run_sysml", return_value=result):
            try:
                invoke("sysml", [MODEL], [], "", expected_verdict=(case, "pass"))
            except SystemExit:
                continue
            raise AssertionError(f"Expected verdict mode accepted {label}")
    print("Expected verdict mode rejected all eight malformed or mismatched reports.")


if __name__ == "__main__":
    check_runner_rejections()
    check_approval_validation()
    check_component_observations()
    check_boolean_observations()
