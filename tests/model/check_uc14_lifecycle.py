"""Drive UC14 lifecycle instances and check the state and receipts of each run."""

import json
import re

from check_uc14_workflow import ROOT, draft, invoke, obj, seq, strings


def check(name, accessible, clear, gaps, drafts, verdicts, terminal, redispatch=False):
    examination = obj("Examination", snapshotId='"rev-B"', scope='"api"',
                      accessible=str(accessible).lower(), clearScope=str(clear).lower(),
                      citedEvidence=strings(["rev-B:api/service:8"]), gaps=strings(gaps))
    request = obj("ModellingInvocation", examination=examination, submissions=seq(drafts))
    pins, checks = [], []

    def observe(label, comparison):
        pins.append(label)
        checks.append(f"assign {label} := {comparison};")

    life = "receiver.life.result"
    observe("finished", f"{life}->notEmpty()")
    observe("replyCount", f"{life}.presentations->size() == {len(verdicts)}")
    if terminal == "blocked":
        observe("withheld", f"{life}.evidence->isEmpty()")
        causes = []
        if not accessible:
            causes.append("Requested snapshot inaccessible. Supply access to the requested snapshot.")
        if not clear:
            causes.append("Ambiguous scope. Identify the intended code elements.")
        observe("causeCount", f"{life}.clarification->size() == {len(causes)}")
        for i, reason in enumerate(causes):
            observe(f"cause{i}", f"{life}.clarification->includes({json.dumps(reason)})")
    else:
        observe("version", f'{life}.evidence.snapshotId == "rev-B"')
        observe("scope", f'{life}.evidence.scope == "api"')
        observe("citations", f'{life}.evidence.citedEvidence == "rev-B:api/service:8"')
        observe("noBlock", f"{life}.clarification->isEmpty()")
        observe("gapCount", f"{life}.evidence.gaps->size() == {len(gaps)}")
        for i, gap in enumerate(gaps):
            observe(f"gap{i}", f"{life}.evidence.gaps->includes({json.dumps(gap)})")
    for i, (contents, status, findings, blocker) in enumerate(verdicts, 1):
        reply = f"{life}.presentations#({i})"
        exact = json.dumps(f"package Shared {{ /* {contents} */ }}")
        observe(f"draft{i}", f"{reply}.contents == {exact}")
        observe(f"status{i}", f"{reply}.status == {json.dumps(status)}")
        observe(f"findings{i}", f"{reply}.findings->size() == {len(findings)}")
        for j, finding in enumerate(findings):
            observe(f"finding{i}_{j}", f"{reply}.findings->includes({json.dumps(finding)})")
        observe(f"blocker{i}", f"{reply}.blocker == {json.dumps(blocker)}" if blocker
                else f"{reply}.blocker->isEmpty()")

    send = f"then send {request} to receiver;"
    source = "\n".join(["package TraceUC14 {", "private import ScalarValues::*;",
                        "private import SequenceFunctions::*;", "private import SysengUC14Lifecycle::*;",
                        "private import SysengUC14Examination::*;", "private import SysengUC14Validation::*;",
                        "part receiver { exhibit state life : UC14InvocationLifecycle; }",
                        "action exercise {", *(f"out attribute {pin} : Boolean;" for pin in pins), "first start;", send, send if redispatch else "",
                        "then accept after 1 [SI::s];", "then action inspect {", *checks, "}",
                        "then done;", "}", "}"])
    flags = ["-trace", "-schedule", "declared", "-instantiate", "TraceUC14::receiver",
             "-action", "TraceUC14::exercise", "-advance", "2"]
    model = ROOT / "model"
    sources = [model / "architecture/system.sysml", model / "needs", model / "use_cases/UC14.sysml",
               model / "requirements/UC14_requirements.sysml", model / "verification/UC14_verification.sysml",
               model / "behaviour/workflows/UC14", model / "behaviour/state_machines/UC14_lifecycle.sysml"]
    report, = invoke("sysml", sources, flags, source)
    trace = "\n".join(report["lines"])
    moves = re.findall(r"\[trace\] transition: (\w+) -> (\w+)", trace)
    assert moves == [("ready", "running"), ("running", terminal)], (name, trace)
    ordered = ["requestScopedEvidence", "examine"]
    if terminal == "blocked":
        ordered += ["reportBlocked", "askEngineerForInformation"]
    else:
        ordered += ["examineScopedSources", "returnEvidenceToAgent",
                    "draftWithExplicitGaps" if gaps else "draftSupportedModel"]
    for i in range(len(verdicts)):
        if i:
            ordered.append("reviseFromCorrections")
        ordered += ["submitExactDraft", "checkSubmittedContents", "returnValidationToAgent",
                    "presentDraftEvidenceGapsAndStatus"]
    tokens = re.findall(r"token \d+@(\w+)", trace)
    route_actions = {"requestScopedEvidence", "examine", "examineScopedSources", "returnEvidenceToAgent",
                     "reportBlocked", "askEngineerForInformation", "draftWithExplicitGaps",
                     "draftSupportedModel", "reviseFromCorrections", "submitExactDraft",
                     "checkSubmittedContents", "returnValidationToAgent", "presentDraftEvidenceGapsAndStatus"}
    assert [t for t in tokens if t in route_actions] == ordered, (name, tokens)
    capture = trace.index("materialize: CompletedRun")
    assert trace.index("leave action node: state behavior execute", capture) < trace.index(
        f"transition: running -> {terminal} (event: change)")
    assert "choice step" not in trace
    assert trace.count("ModellingInvocation was consumed by no transition") == int(redispatch)
    values = {pin["name"]: json.loads(pin["value"]) for pin in report["values"]}
    assert all(values.get(pin) is True for pin in pins), (name, values)
    print(f"{name}: {terminal}")


if __name__ == "__main__":
    passed = ("fixed", "passed", [], None)
    replies = [("original", "failed", ["violation"], None), passed, passed,
               ("also fixed", "passed", [], None), ("partial", "incomplete", ["prior finding"], "interrupted")]
    drafts = [draft(content, passed=status == "passed", violation=status == "failed",
                    findings=findings, blocker=blocker) for content, status, findings, blocker in replies]
    check("blocked with supplied draft", False, True, [], drafts[:1], [], "blocked")
    check("ambiguous scope", True, False, [], [], [], "blocked")
    check("both blockers", False, False, [], [], [], "blocked", redispatch=True)
    check("clarified fresh request", True, True, [], [], [], "evidenceReturned")
    check("partial evidence only", True, True, ["missing config"], [], [], "evidenceReturned")
    check("successive same-name submissions", True, True, ["missing config"], drafts, replies,
          "reviewDelivered", redispatch=True)
    check("established violation before interruption", True, True, [],
          [draft("original", violation=True, findings=["violation"], blocker="later interruption")],
          replies[:1], "reviewDelivered")
