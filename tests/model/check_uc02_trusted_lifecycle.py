"""Check trusted settlement decisions and the native UC02 receiver's transitions."""

from check_uc01_workflow import invoke
from check_uc02_workflow import ROOT

FIXTURES = ROOT / "tests/model/verification/UC02"
SETTLEMENT = "UC02SettlementControl"
ORDER = "SysengUC02EvidenceOrder::PlanningOrderDisposition"
LIFECYCLE = "UC02TrustedLifecycleControl"


def settlement():
    cases = [
        ("operationError", "returnConfirmed", "candidate", "preserveAccepted"),
        ("inspectAndBuild", "failureConfirmed", None, "acceptOpen"),
        ("saveRetainedCandidate", "missingBlocker", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "blankBlocker", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "whitespaceBlocker", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "unicodeWhitespaceBlocker", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "paddedBlocker", "candidate", "acceptOpen"),
        ("saveRetainedCandidate", "mismatchedBlocker", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "unboundBlocker", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "missingBlockerProof", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "returnConfirmed", "candidate", "acceptClosed"),
        ("saveRetainedCandidate", "copiedReturn", "copiedPlan", "acceptClosed"),
        ("saveRetainedCandidate", "copiedReturn", "alteredPlan", "effectUnresolved"),
        ("saveRetainedCandidate", "uncertain", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "wrongInvocation", "candidate", "effectUnresolved"),
        ("refuse", "refuseConfirmed", None, "retainReplyOnly"),
        ("saveRetainedCandidate", "contradictory", "candidate", "effectUnresolved"),
        ("inspectAndBuild", "aborted", None, "preserveAccepted"),
        ("saveRetainedCandidate", "mismatchedReturn", "candidate", "effectUnresolved"),
        ("saveRetainedCandidate", "returnConfirmed", "otherPlan", "effectUnresolved"),
        ("saveRetainedCandidate", "returnConfirmed", None, "effectUnresolved"),
        ("saveRetainedCandidate", None, "candidate", "effectUnresolved"),
    ]

    def fixture_item(item):
        return f"{SETTLEMENT}::{item}" if item else "()"

    flags = ["-instantiate", f"{SETTLEMENT}::system"]
    for order, evidence, retained, _ in cases:
        flags.extend(("-analysis", f"{SETTLEMENT}::CheckSettlement({ORDER}::{order}, "
                      f"{fixture_item(evidence)}, {fixture_item(retained)}) {SETTLEMENT}::system"))

    reports = invoke("sysml", [ROOT / "model"], flags,
                     (FIXTURES / "Stage5_UC02_trusted_settlement.sysml").read_text())
    assert len(reports) == len(cases)
    for (order, evidence, retained, expected), report in zip(cases, reports):
        result, = report["values"]
        assert result["value"].split("::")[-1] == expected, (order, evidence, retained, result)
    print(f"Trusted settlement: {len(cases)} evidence controls passed")


def lifecycle(schedule):
    flags = ["-trace", "-schedule", schedule]
    for receiver in ("receiver", "cold", "wrongScope"):
        flags.extend(("-instantiate", f"{LIFECYCLE}::{receiver}"))
    flags.extend(("-action", f"{LIFECYCLE}::drive", "-advance", "33"))
    report, = invoke(
        "sysml", [ROOT / "model"], flags, (FIXTURES / "Stage5_UC02_trusted_lifecycle.sysml").read_text(),
        extra_inputs=[FIXTURES / "Stage5_UC02_trusted_evidence.sysml", FIXTURES / "Stage5_UC02_trusted_settlement.sysml"],
    )
    results = {pin["name"]: pin["value"] for pin in report["values"] if "." not in pin["name"]}
    assert results == dict.fromkeys((
        "conflictingLiveViewRejected", "conflictingLivePinRejected", "confirmedClosure", "failureKeptCandidate", "mismatchedInitialCandidateRejected", "forgedRecoveryRejected", "recoveredClosure",
        "retriesHeldBetweenEffects", "remainingRetriesRefusedAfterRecovery", "queuedRetryWaitsForCurrentEvidence", "queuedRetryRunsAfterConfirmedFailure", "competingRetryHeld", "stableOwnerSurvivesRejectedForeignCall", "stableOpenOwnerQueuesAfterForeignCall", "competingRetriesRefusedAfterClosure", "substitutedCandidateRejected", "changedRetryRecordRejected", "coldReplayRejected", "coldDifferentInvocationRejected", "coldUncertainEffectRejected", "inputAbortReported",
        "freshUsesVerifiedWork", "replayKeptCandidate", "retryUsesOnlyRetainedWork",
        "staleLeftStateUnbound", "uncertaintyLeftStateUnbound",
        "unscopedRecoveryRejected", "verifiedRecoveryInstalled",
    ), "true"), results
    moves = [line.split("transition: ")[1].split(" (event:")[0].strip()
             for line in report["lines"] if "transition: " in line]
    assert moves.count("evaluatingTrusted -> awaitingTrustedOutcome") == 4, moves
    assert moves.count("evaluatingTrusted -> trustedComplete") == 12, moves
    assert moves.count("applyingTrustedOutcome -> reconcilingTrustedEffect") == 3, moves
    assert moves.count("trustedComplete -> closed") == 1
    assert moves.count("refuseSettledRetries -> closed") == 4, moves
    assert sum("consumed by no transition" in line for line in report["lines"]) == 3
    print(f"Trusted native lifecycle ({schedule}): {len(results)} state observations passed across three receivers")


def recovery_trace(schedule, action, observations):
    scope = "UC02FencedSaveRecoveryControl"
    flags = ["-trace", "-schedule", schedule, "-instantiate", f"{scope}::original", "-instantiate", f"{scope}::cold",
             "-action", f"{scope}::{action}", "-advance", "15"]
    report, = invoke(
        "sysml", [ROOT / "model"], flags, (FIXTURES / "Stage5_UC02_fenced_save_recovery.sysml").read_text(),
        extra_inputs=[FIXTURES / "Stage5_UC02_trusted_evidence.sysml", FIXTURES / "Stage5_UC02_trusted_settlement.sysml",
                      FIXTURES / "Stage5_UC02_trusted_lifecycle.sysml"],
    )
    results = {pin["name"]: pin["value"] for pin in report["values"] if "." not in pin["name"]}
    assert results == dict.fromkeys(observations, "true"), results
    moves = [line.split("transition: ")[1].split(" (event:")[0].strip()
             for line in report["lines"] if "transition: " in line]
    restored = int(action != "driveLiveAbort")
    assert moves.count("awaitingSubmission -> reconcilingTrustedEffect") == restored, moves
    assert moves.count("evaluatingTrusted -> awaitingTrustedOutcome") == 1 + restored, moves
    assert moves.count("reconcilingTrustedEffect -> applyingTrustedOutcome") == restored, moves
    print(f"Trusted fenced-save recovery ({schedule}): {len(results)} state observations passed")


if __name__ == "__main__":
    settlement()
    for schedule in ("declared", "reverse"):
        lifecycle(schedule)
        recovery_trace(schedule, "driveRecovery", ("rejectedUnverified", "preservedUnresolved",
                                              "acceptedOriginalNonCommit", "retryUsesOriginalCandidate"))
        recovery_trace(schedule, "driveQueuedRecovery", ("priorAcceptedAndQueueRestored", "closedWithAttributedRefusal"))
        recovery_trace(schedule, "driveLiveAbort", ("unrelatedNoticesIgnored", "acceptedAbortKeptState"))
