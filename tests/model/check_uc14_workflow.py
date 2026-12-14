"""Trace UC14 examination, clarification, partial evidence and corrected drafts."""

import json
import re

from check_uc02_workflow import ROOT, invoke, obj, seq, strings


def draft(contents, passed=False, violation=False, findings=(), blocker=None):
    return obj("Submission", contents=json.dumps(f"package Shared {{ /* {contents} */ }}"), allChecksSucceeded=str(passed).lower(),
               violationEstablished=str(violation).lower(), findings=strings(findings),
               blocker=json.dumps(blocker) if blocker else "()")


def check():
    attempts = [
        draft("model v1", violation=True, findings=["bad binding"]),
        draft("model v2", passed=True), draft("model v3", passed=True),
        draft("model v4", findings=["prior finding"], blocker="check interrupted"),
    ]
    cases = [
        ("v1", "api", False, True, [], []),
        ("v2", "api", True, False, [], []),
        ("v2", "api", True, True, [], attempts[:1]),
        ("v1", "api", True, True, ["policy requires runtime config"], attempts),
        ("v1", "cli", True, True, [], attempts[1:2]),
        ("v1", "api", True, True, [], []),
        ("v1", "api", False, False, [], []),
    ]
    actions, observations, expected = [], [], {}
    for i, (version, scope, accessible, clear, gaps, submissions) in enumerate(cases):
        citation = f"{version}:{scope}/src:1 implements {scope} in {version}"
        request = obj("Examination", snapshotId=json.dumps(version), scope=json.dumps(scope),
                      accessible=str(accessible).lower(), clearScope=str(clear).lower(),
                      citedEvidence=strings([citation]), gaps=strings(gaps))
        label = f"call{i}"
        actions.append(f"then action {label} : ModelExistingCodebaseWorkflow {{ "
                       f"in item :>> examination = {request}; in item :>> submissions = {seq(submissions)}; }}")
        assignments = []

        def observe(name, expression, value):
            pin = f"{name}{i}"
            observations.append(f"out attribute {pin} : Boolean;")
            assignments.append(f"assign {pin} := {expression};")
            expected[pin] = value

        observe("receipt", f"{label}.presentations->size() == {len(submissions)}", True)
        observe("evidence", f"{label}.evidence->notEmpty()", accessible and clear)
        if accessible and clear:
            observe("source", f'{label}.evidence.citedEvidence == {json.dumps(citation)}', True)
            observe("gapCount", f"{label}.evidence.gaps->size() == {len(gaps)}", True)
        else:
            reasons = []
            if not accessible:
                reasons.append("Requested snapshot inaccessible. Supply access to the requested snapshot.")
            if not clear:
                reasons.append("Ambiguous scope. Identify the intended code elements.")
            observe("reasonCount", f"{label}.clarification->size() == {len(reasons)}", True)
            for j, reason in enumerate(reasons):
                observe(f"reason{j}", f"{label}.clarification->includes({json.dumps(reason)})", True)
        for j, submission in enumerate(submissions, 1):
            index = attempts.index(submission)
            receipt = f"{label}.presentations#({j})"
            status = ["failed", "passed", "passed", "incomplete"][index]
            exact_draft = json.dumps(f"package Shared {{ /* model v{index + 1} */ }}")
            observe(f"draft{j}", f"{receipt}.contents == {exact_draft}", True)
            observe(f"verdict{j}", f'{receipt}.status == "{status}"', True)
            if index == 3:
                observe("blocker", f'{receipt}.blocker == "check interrupted"', True)
                observe("finding", f'{receipt}.findings == "prior finding"', True)
        actions.append(f"then action inspect{i} {{ " + " ".join(assignments) + " }")
    source = """package UC14Trace {
        private import ScalarValues::*;
        private import SequenceFunctions::*;
        private import SysengUC14Workflow::*;
        private import SysengUC14Examination::*;
        private import SysengUC14Validation::*;
        action exercise {
    """ + "\n".join(observations + ["first start;"] + actions + ["then done;", "}", "}"])
    model = ROOT / "model"
    sources = [model / "architecture/system.sysml", model / "needs", model / "use_cases/UC14.sysml",
               model / "behaviour/workflows/UC14"]
    report, = invoke("sysml", sources, ["-trace", "-action", "UC14Trace::exercise"], source)
    values = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in expected}
    assert values == expected, {k: (values.get(k), v) for k, v in expected.items() if values.get(k) != v}
    tokens = [match[1] for line in report["lines"] if (match := re.search(r"token \d+@(\w+)", line))]
    route_actions = {"requestScopedEvidence", "examine", "examineScopedSources", "reportBlocked",
                     "askEngineerForInformation", "returnEvidenceToAgent", "draftWithExplicitGaps",
                     "draftSupportedModel", "submitExactDraft", "checkSubmittedContents",
                     "returnValidationToAgent", "presentDraftEvidenceGapsAndStatus", "reviseFromCorrections"}
    for i, (_, _, accessible, clear, gaps, submissions) in enumerate(cases):
        path = tokens[tokens.index(f"call{i}") + 1:tokens.index(f"inspect{i}")]
        ordered = ["requestScopedEvidence", "examine"]
        if accessible and clear:
            ordered += ["examineScopedSources", "returnEvidenceToAgent",
                        "draftWithExplicitGaps" if gaps else "draftSupportedModel"]
        else:
            ordered += ["reportBlocked", "askEngineerForInformation"]
        for j in range(len(submissions)):
            if j:
                ordered.append("reviseFromCorrections")
            ordered += ["submitExactDraft", "checkSubmittedContents", "returnValidationToAgent",
                        "presentDraftEvidenceGapsAndStatus"]
        assert [token for token in path if token in route_actions] == ordered, path
    print(f"UC14: {len(cases)} request traces passed")


if __name__ == "__main__":
    check()
