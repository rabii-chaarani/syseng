"""Execute the modeled producer prerequisite using the approved interface fixture."""

import argparse
from pathlib import Path
import re

from check_uc01_scenario_interfaces import check_interfaces
from check_uc01_workflow import invoke


def observation_value(values):
    members = ",\n            ".join(f"{name} = {value}" for name, value in values.items())
    return f"new ScenarioProducerObservations({members})"


def scoped_read(caller, target, record):
    return ("new ProducerScopedRead(authority = "
            f"ReadScenarioAgreementAuthority({caller}, {target}, {record}))")


def no_intent_observation(agreement, outcome, start_capture):
    return (f"new ProducerNoIntentObservation(currentAgreement = {agreement}, "
            f"outcome = {outcome}, startObservation = {start_capture})")


def omission_observation(record):
    return ("new ProducerOmissionObservation("
            f"ordinaryVote = BindReviewDecision(ordinaryReview, authenticatedEngineer, {record}.review.offer), "
            "scenarioAgreement = BindScenarioReviewDecision(ordinaryReview, authenticatedEngineer, "
            f"{record}.review, {record}.checkedOffer.proposal, {record}.checkedOffer.verified))")


def add_producer_controls(fixture, check):
    fixture.blocks.extend((
        "private import SysengUC01ScenarioProducerVerification::*;",
        "private import SysengUC01EarlySimulation::RunRequestedEarlySimulation;",
        "private import SysengSystem::Syseng;",
        "private import VerificationCases::VerdictKind;",
        "part producerAnalysisSubject : Syseng;",
        "item initialProducerRecord : UC01ScenarioAgreementRecord[0..1] = ();",
    ))
    stale = fixture.obj("staleProducerTarget", "UC01EarlyTarget", {
        "attemptId": "acceptedAttempt", "scenarioId": "ScenarioModel::Inspect",
    }, {"revision": "olderRevision"})
    pending = "persistedPending.record"
    accepted = "captureFromPending.scenarioAgreement"
    committed = "storedA.record"
    reviewer = "authenticatedEngineer"
    observation = "selectA.request.atSelection"

    before_issue = f"""
then action readBeforeIssue {{
    out item capture : ProducerScopedRead;
    first start;
    then action scopedRead {{
        assign capture := {scoped_read(reviewer, "exactTarget", "initialProducerRecord")};
    }}
    then done;
}}
"""
    before_retirement = f"""
then action recordAgreement {{
    out attribute result : UC01ScenarioAgreementOutcome = UC01ScenarioAgreementOutcome::unavailable;
    first start;
    then action compareAndStore {{
        assign result := CompareScenarioAgreementChange({reviewer}, {pending},
            new UC01ScenarioAgreementChange(expected = {pending}.review, acceptAgreement = {accepted}), ());
    }}
    then done;
}}
then action readAgreement {{
    out item storedAuthority : UC01ScenarioAgreementRecord[0..1];
    first start;
    then action scopedRead {{
        assign storedAuthority := ReadScenarioAgreementAuthority({reviewer}, exactTarget, {committed});
    }}
    then done;
}}
then action replayAgreement {{
    out attribute result : UC01ScenarioAgreementOutcome;
    first start;
    then action compareReplay {{
        assign result := CompareScenarioAgreementChange({reviewer}, {committed},
            new UC01ScenarioAgreementChange(expected = {pending}.review, acceptAgreement = {accepted}), ());
    }}
    then done;
}}
then action readAfterReplay {{
    out item storedAuthority : UC01ScenarioAgreementRecord[0..1];
    first start;
    then action scopedRead {{
        assign storedAuthority := ReadScenarioAgreementAuthority({reviewer}, exactTarget, {committed});
    }}
    then done;
}}
then action withoutExplicitIntent : RunRequestedEarlySimulation {{
    in item :>> requested = exactTarget;
}}
then action observeWithoutIntent {{
    out item capture : ProducerNoIntentObservation;
    first start;
    then action observeGuard {{
        assign capture := {no_intent_observation(observation, 'withoutExplicitIntent.outcome',
            'new ProducerStartObservation(started = withoutExplicitIntent.started)')};
    }}
    then done;
}}
"""

    def read_controls(record, retired):
        return {
            "staleReadback": scoped_read(reviewer, stale, record),
            "foreignReadback": scoped_read("otherAuthenticatedProject", "exactTarget", record),
            "retiredReadback": scoped_read(reviewer, "exactTarget", retired),
        }

    dynamic = {
        "before": "readBeforeIssue.capture",
        "pending": pending,
        "accepted": accepted,
        "commit": "recordAgreement.result",
        "readback": "readAgreement.storedAuthority",
        "replay": "replayAgreement.result",
        "afterReplay": "readAfterReplay.storedAuthority",
        "omission": omission_observation(pending),
        "withoutIntent": "observeWithoutIntent.capture",
        **read_controls(committed, "storedRetirement.record"),
    }
    after_retirement = f"""
then action prepareProducerObservations {{
    out item evidence : ScenarioProducerObservations;
    out item missingReadback : ScenarioProducerObservations;
    first start;
    then action collect {{
        assign evidence := {observation_value(dynamic)};
        assign missingReadback := {observation_value(dict(dynamic, readback="()"))};
    }}
    then done;
}}
"""
    check("producerPrerequisite",
          "ScenarioProducerVerdict(prepareProducerObservations.evidence) == VerdictKind::pass")
    check("missingIndependentReadbackFails",
          "ScenarioProducerVerdict(prepareProducerObservations.missingReadback) == VerdictKind::fail")
    check("effectiveClosureReadback",
          'readAgreement.storedAuthority.accepted.verified.terms.closureFingerprint == "closure-hash"')
    check("noExplicitIntentWithRetainedAgreement",
          "observeWithoutIntent.capture.currentAgreement->notEmpty() and "
          "withoutExplicitIntent.outcome == UC01Outcome::rejected and withoutExplicitIntent.started->isEmpty()")

    # The declared analysis separately checks a typed fixture built from the
    # same Stage 7 controlled records. The dynamic trace above exercises the
    # actual modeled producer, controlled commit and independent readbacks.
    fixture.blocks.append("""item analysisPending : UC01ScenarioAgreementRecord = new UC01ScenarioAgreementRecord(
    review = exactReviewScope, checkedOffer = originalCheckedOffer);""")
    live = "active"
    readback = f"ReadScenarioAgreementAuthority({reviewer}, exactTarget, {live})"
    no_start = "new ProducerStartObservation(started = ())"
    formal = {
        "before": scoped_read(reviewer, "exactTarget", "initialProducerRecord"),
        "pending": "analysisPending",
        "accepted": "scopedAgreement",
        "commit": f"CompareScenarioAgreementChange({reviewer}, analysisPending, retain, ())",
        "readback": readback,
        "replay": f"CompareScenarioAgreementChange({reviewer}, {live}, retain, ())",
        "afterReplay": readback,
        "omission": omission_observation("analysisPending"),
        "withoutIntent": no_intent_observation("scopedAgreement", "UC01Outcome::rejected", no_start),
        **read_controls(live, "retired"),
    }
    fixture.blocks.append(f"item completeProducer : ScenarioProducerObservations = {observation_value(formal)};")
    for field in ("before", "omission", "staleReadback", "foreignReadback", "retiredReadback", "withoutIntent"):
        missing = dict(formal, **{field: "()"})
        fixture.blocks.append(
            f"item missing_{field} : ScenarioProducerObservations = {observation_value(missing)};")
    missing_start = dict(formal, withoutIntent=no_intent_observation(
        "scopedAgreement", "UC01Outcome::rejected", "()"))
    fixture.blocks.append(
        f"item missing_startObservation : ScenarioProducerObservations = {observation_value(missing_start)};")
    check("activeRecordsBeforeRetirementNotice",
          "pendingRetirement.oldRecordActive and pendingRetirement.admissionDenied "
          "and pendingRetirement.launch->isEmpty()")
    return before_issue, before_retirement, after_retirement


def verify_declared_case(sysml, root, source):
    scope = "UC01Fixture"
    subject = f"{scope}::producerAnalysisSubject"
    case = "SysengUC01ScenarioProducerVerification::CheckProtectedScenarioAgreementProducer"
    values = {"completeProducer": "pass", **{
        f"missing_{field}": "fail"
        for field in ("before", "omission", "staleReadback", "foreignReadback",
                      "retiredReadback", "withoutIntent", "startObservation")
    }}
    flags = ["-instantiate", subject]
    for observation in values:
        flags.extend(("-analysis", f"{case}(observations={scope}::{observation}) {subject}"))
    reports = invoke(sysml, [root / "model"], flags, source,
                     [root / "tests/model/UC01_workflow_fixtures.sysml"])
    verdicts = {}
    for report in reports:
        observation = report["subject"].split(f"observations={scope}::", 1)[1].split(")", 1)[0]
        verdicts[observation] = [entry["value"] for entry in report["values"] if entry["name"] == "verdict"]
    expected = {observation: [f"[VerdictKind::{verdict}]"] for observation, verdict in values.items()}
    if verdicts != expected:
        raise SystemExit(f"Declared producer analysis expected {expected!r}, observed {verdicts!r}.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    report, source = check_interfaces(args.sysml, root, add_producer_controls)
    actions = {match.group(1) for line in report["lines"]
               if (match := re.search(r"token \d+@(\w+)", line))}
    if "refuseRequest" not in actions or actions & {"admitExecution", "launchScenario", "observeTerminal"}:
        raise SystemExit("The controlled no-intent request must refuse before admission and simulator entry.")
    verify_declared_case(args.sysml, root, source)
    print("UC01 modeled producer passed with retained authority and zero simulator dispatches. "
          "The declared analysis passes the complete fixture and rejects each missing capture.")


if __name__ == "__main__":
    main()
