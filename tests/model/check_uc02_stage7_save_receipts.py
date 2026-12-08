"""Exercise gateway-side UC02 save receipt evidence without a product provider."""
import json


from check_uc01_workflow import invoke
from check_uc02_workflow import ROOT

FIXTURE = "UC02Stage7SaveReceiptFixtures"


def main():
    cases = [
        ("failed", True, True, "verified", None, "failedSaveConfirmed"),
        ("committed", True, True, None, "delivered", "savedAndReturnedConfirmed"),
        ("failed", False, True, "verified", None, "unresolved"),
        ("failed", True, False, "verified", None, "unresolved"),
        (None, True, True, "verified", None, "unresolved"),
        ("legacyReceipt", True, True, "verified", None, "unresolved"),
        ("wrongScopeReceipt", True, True, "verified", None, "unresolved"),
        ("wrongRoleReceipt", True, True, "verified", None, "unresolved"),
        ("staleReceipt", True, True, "verified", None, "unresolved"),
        ("changedPayloadReceipt", True, True, "verified", None, "unresolved"),
        ("changedPinReceipt", True, True, "verified", None, "unresolved"),
        ("contradictory", True, True, "verified", None, "unresolved"),
        ("failed", True, True, "trimmed", None, "unresolved"),
        ("failed", True, True, "badEncoding", None, "unresolved"),
        ("failed", True, True, "badContent", None, "unresolved"),
        ("failed", True, True, "wrongDiagnosticReceipt", None, "unresolved"),
        ("failed", True, True, "wrongDiagnosticBytes", None, "unresolved"),
        ("failed", True, True, None, None, "unresolved"),
        ("failed", True, True, "verified", "delivered", "unresolved"),
        ("committed", True, True, None, None, "unresolved"),
        ("committed", True, True, None, "publicationUnproved", "unresolved"),
        ("committed", True, True, None, "wrongPublication", "unresolved"),
        ("committed", True, True, None, "wrongPublicationReceipt", "unresolved"),
        ("committed", True, True, None, "wrongDeliveredRequest", "unresolved"),
    ]

    def item(name):
        return f"{FIXTURE}::{name}" if name else "()"

    flags = ["-instantiate", f"{FIXTURE}::product"]
    for receipt, authority, unsettled, diagnostic, publication, _ in cases:
        flags.extend(("-analysis", f"{FIXTURE}::CheckReceipt({item(receipt)}, {str(authority).lower()}, "
                      f"{str(unsettled).lower()}, {item(diagnostic)}, {item(publication)}) {FIXTURE}::product"))
    source = (ROOT / "tests/model/UC02_Stage7_save_receipt_fixtures.sysml").read_text()
    reports = invoke("sysml", [ROOT / "model"], flags, source)
    assert len(reports) == len(cases), len(reports)
    for case, report in zip(cases, reports):
        result, = report["values"]
        assert result["value"].split("::")[-1] == case[-1], (case, result)
    print(f"{len(cases)} UC02 store receipt and publication controls passed")

    owner_cases = [
        ("failed", True, "failedReply", '"open"', "verified", None, "failedRetained", "pinned-revision", "failedSaveConfirmed"),
        ("failed", True, "modifiedReply", '"open"', "verified", None, "failedRetained", "pinned-revision", "effectUnestablished"),
        ("failed", True, "foreignReply", '"open"', "verified", None, "failedRetained", "pinned-revision", "effectUnestablished"),
        ("failed", True, "wrongRequestReply", '"open"', "verified", None, "failedRetained", "pinned-revision", "effectUnestablished"),
        ("failed", False, "failedReply", '"open"', "verified", None, "failedRetained", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", '"accepted-record"', None, "delivered", "publicationPending", "pinned-revision", "savedAndReturnedConfirmed"),
        ("committed", True, "emptyPlanReply", '"accepted-record"', None, "delivered", "publicationPending", "pinned-revision", "effectUnestablished"),
        ("committed", True, "changedPlanReply", '"accepted-record"', None, "delivered", "publicationPending", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", '"accepted-record"', None, "changedDeliveredPlan", "publicationPending", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", '"accepted-record"', None, "wrongDeliveredRequest", "publicationPending", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", '"other-record"', None, "delivered", "publicationPending", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", "()", None, "delivered", "publicationPending", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", '"accepted-record"', None, "delivered", "wrongRetainedReceipt", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", '"accepted-record"', None, "delivered", "failedRetained", "pinned-revision", "effectUnestablished"),
        ("committed", True, "planReply", '"accepted-record"', None, "delivered", "publicationPending", "other-pin", "effectUnestablished"),
        ("changedPinCommit", True, "planReply", '"accepted-record"', None, "changedPinPublication", "changedPinFence", "pinned-revision", "effectUnestablished"),
    ]
    flags = ["-instantiate", f"{FIXTURE}::product"]
    for receipt, authority, reply, accepted, diagnostic, publication, fence, pin, _ in owner_cases:
        flags.extend(("-analysis", f"{FIXTURE}::CheckOwnerReceipt({item(receipt)}, {str(authority).lower()}, "
                      f'{item(reply)}, {accepted}, {item(diagnostic)}, {item(publication)}, {item(fence)}, "{pin}") {FIXTURE}::product'))
    reports = invoke("sysml", [ROOT / "model"], flags, source)
    assert len(reports) == len(owner_cases), len(reports)
    for case, report in zip(owner_cases, reports):
        result, = report["values"]
        assert result["value"].split("::")[-1] == case[-1], (case, result)
    print(f"{len(owner_cases)} correlated owner receipt controls passed")



    admission_cases = [
        ("admitted", True, "invocation", "true"),
        ("admitted", False, "invocation", "false"),
        ("admitted", True, "stale-invocation", "false"),
        ("foreignAdmission", True, "invocation", "false"),
        ("roleAdmission", True, "invocation", "false"),
        ("wrongOwnerAdmission", True, "invocation", "false"),
        ("unresolvedAdmission", True, "invocation", "false"),
        ("replayedAdmission", True, "invocation", "false"),
        ("staleAdmission", True, "invocation", "false"),
        ("substitutedAdmission", True, "invocation", "false"),
    ]
    flags = ["-instantiate", f"{FIXTURE}::product"]
    for admission, authority, invocation, _ in admission_cases:
        flags.extend(("-analysis", f'{FIXTURE}::CheckAdmission({item(admission)}, {str(authority).lower()}, '
                      f'"{invocation}") {FIXTURE}::product'))
    reports = invoke("sysml", [ROOT / "model"], flags, source)
    assert len(reports) == len(admission_cases), len(reports)
    for case, report in zip(admission_cases, reports):
        result, = report["values"]
        assert result["value"] == case[-1], (case, result)
    print(f"{len(admission_cases)} planning admission authority controls passed")


    continuation = [("plan-1", "true"), ("other-plan", "false")]
    flags = ["-instantiate", f"{FIXTURE}::product"]
    for key, _ in continuation:
        flags.extend(("-analysis", f'{FIXTURE}::CheckContinuation("{key}") {FIXTURE}::product'))
    reports = invoke("sysml", [ROOT / "model"], flags, source)
    assert len(reports) == len(continuation), len(reports)
    for case, report in zip(continuation, reports):
        result, = report["values"]
        assert result["value"] == case[-1], (case, result)
    print(f"{len(continuation)} continuation request identity controls passed")

    reads = [
        ("durableRequest", "currentRecord", True, True, '"record-bytes"', "true"),
        ("durableRequest", "oldRecord", True, True, '"record-bytes"', "false"),
        ("durableRequest", "changedRecordPin", True, True, '"record-bytes"', "false"),
        ("durableRequest", "currentRecord", True, True, '"changed-bytes"', "false"),
        ("durableRequest", "currentRecord", False, True, '"record-bytes"', "false"),
        ("durableRequest", "currentRecord", True, False, '"record-bytes"', "false"),
        ("durableRequest", "verifiedMissing", True, True, "()", "true"),
        ("durableRequest", "noAcceptedPhase", True, True, '"record-bytes"', "false"),
        ("ruleRead", "realRules", True, True, '"rule-bytes"', "true"),
        ("ruleRead", "substitutedRules", True, True, '"rule-bytes"', "false"),
        ("revisionWithoutKey", "keylessRevision", True, True, '"revision-bytes"', "false"),
        ("legacyRead", "unpinnedCorrection", True, True, '"record-bytes"', "false"),
        ("legacyRead", "legacySaveRetry", True, True, '"record-bytes"', "true"),
    ]
    flags = ["-instantiate", f"{FIXTURE}::product"]
    for request, receipt, provider, current, payload, _ in reads:
        args = (item(request), item(receipt), str(provider).lower(), str(current).lower(), payload)
        flags.extend(("-analysis", f"{FIXTURE}::CheckInputRead({', '.join(args)}) {FIXTURE}::product"))
    reports = invoke("sysml", [ROOT / "model"], flags, source)
    assert len(reports) == len(reads), len(reports)
    for case, report in zip(reads, reports):
        result, = report["values"]
        assert result["value"] == case[-1], (case, result)
    print(f"{len(reads)} independently correlated planning input controls passed")

    fences = [
        ("storeOpen", False, True, "true"),
        ("storeOpen", False, False, "false"),
        ("storeOpen", True, True, "false"),
        ("publicationPending", False, True, "false"),
        ("publicationPending", True, True, "true"),
        ("publicationPending", True, False, "false"),
        ("wrongRetainedReceipt", True, True, "false"),
        ("settled", True, True, "false"),
    ]
    flags = ["-instantiate", f"{FIXTURE}::product"]
    for state, retained, authority, _ in fences:
        args = (item(state), str(retained).lower(), str(authority).lower())
        flags.extend(("-analysis", f"{FIXTURE}::CheckStoreFence({', '.join(args)}) {FIXTURE}::product"))
    reports = invoke("sysml", [ROOT / "model"], flags, source)
    assert len(reports) == len(fences), len(reports)
    for case, report in zip(fences, reports):
        result, = report["values"]
        assert result["value"] == case[-1], (case, result)
    print(f"{len(fences)} store-response and request-effect fence controls passed")

    recovery = [
        # Initial response, elapsed exchange, outstanding read, read echo, stored response, provider, initial diagnostic, read diagnostic.
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", None, True, None, None, "fenced"),
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", "committed", True, None, None, "committed"),
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", "failed", True, None, "verified", "failedSaveConfirmed"),
        ("storeOpen", "contradictory", False, "recoveryRead", "recoveryRead", "committed", True, None, None, "committed"),
        ("storeOpen", None, True, "recoveryRead", "recoveryRead", "committed", True, None, None, "committed"),
        ("storeOpen", None, False, "recoveryRead", "recoveryRead", "committed", True, None, None, "outstanding"),
        ("storeOpen", "unknown", False, "recoveryRead", "staleRecoveryRead", "committed", True, None, None, "fenced"),
        ("storeOpen", "unknown", False, None, "recoveryRead", "committed", True, None, None, "fenced"),
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", "committed", False, None, None, "fenced"),
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", "changedPinCommit", True, None, None, "fenced"),
        ("storeOpen", "unknown", False, "reusedExchange", "reusedExchange", "committed", True, None, None, "fenced"),
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", "unknown", True, None, None, "fenced"),
        ("publicationPending", None, False, "recoveryRead", "recoveryRead", "failed", True, None, "verified", "committed"),
        ("settled", None, False, "recoveryRead", "recoveryRead", "failed", True, None, "verified", "settled"),
        ("storeOpen", "incompleteFailure", False, "recoveryRead", "recoveryRead", "failed", True, None, "verified", "failedSaveConfirmed"),
        ("storeOpen", "failed", False, "recoveryRead", "recoveryRead", "failed", True, "badEncoding", "verified", "failedSaveConfirmed"),
        ("storeOpen", "unrelatedFailure", False, "recoveryRead", "recoveryRead", "failed", True, "verified", "verified", "failedSaveConfirmed"),
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", "failed", True, None, "badEncoding", "fenced"),
        ("storeOpen", "unknown", False, "recoveryRead", "recoveryRead", "incompleteFailure", True, None, "verified", "fenced"),
    ]
    flags = ["-instantiate", f"{FIXTURE}::product"]
    for current, initial, expired, pending, echo, original, provider, initial_diagnostic, read_diagnostic, _ in recovery:
        args = (item(current), item(initial), str(expired).lower(), item(pending), item(echo), item(original),
                str(provider).lower(), item(initial_diagnostic), item(read_diagnostic))
        flags.extend(("-analysis", f"{FIXTURE}::CheckReconciliation({', '.join(args)}) {FIXTURE}::product"))
    reports = invoke("sysml", [ROOT / "model"], flags, source)
    assert len(reports) == len(recovery), len(reports)
    for case, report in zip(recovery, reports):
        result, = report["values"]
        assert json.loads(result["value"]) == case[-1], (case, result)
    print(f"{len(recovery)} independent save-effect reconciliation controls passed")

    restore_cases = [
        (("storeOpen", "currentCheckpoint", '"current-context"', '"ordered-plan"', "true", '"pinned-revision"'), "true"),
        (("publicationPending", "currentCheckpoint", '"current-context"', '"ordered-plan"', "true", '"pinned-revision"'), "true"),
        (("settled", "currentCheckpoint", '"current-context"', '"ordered-plan"', "true", '"pinned-revision"'), "false"),
        (("publicationPending", "foreignCheckpoint", '"current-context"', '"ordered-plan"', "true", '"pinned-revision"'), "false"),
        (("publicationPending", "currentCheckpoint", '"current-context"', '"ordered-plan"', "true", '"different-pin"'), "false"),
        (("publicationPending", "currentCheckpoint", '"other-context"', '"ordered-plan"', "true", '"pinned-revision"'), "false"),
        (("publicationPending", "currentCheckpoint", '"current-context"', '"other-payload"', "true", '"pinned-revision"'), "false"),
        (("publicationPending", "currentCheckpoint", '"current-context"', '"ordered-plan"', "false", '"pinned-revision"'), "false"),
    ]
    restore_cases.extend([
        (("failedRetained", "queuedCheckpoint", '"current-context"', '"ordered-plan"', "true", '"pinned-revision"'), "true"),
        (("failedRetained", "missingDispatch", '"current-context"', '"ordered-plan"', "true", '"pinned-revision"'), "false"),
        (("failedRetained", "wrongDispatchScope", '"current-context"', '"ordered-plan"', "true", '"pinned-revision"'), "false"),
    ])
    readmission_cases = [
        (("engineer", '"review"', "true", "SysengUC02TrustedEvents::PlanningRequestEffectAuthority::settled"), "true"),
        (("agentRole", '"review"', "true", "SysengUC02TrustedEvents::PlanningRequestEffectAuthority::settled"), "false"),
        (("engineer", '"replacement"', "true", "SysengUC02TrustedEvents::PlanningRequestEffectAuthority::settled"), "false"),
        (("engineer", '"review"', "false", "SysengUC02TrustedEvents::PlanningRequestEffectAuthority::settled"), "false"),
        (("engineer", '"review"', "true", "SysengUC02TrustedEvents::PlanningRequestEffectAuthority::unresolved"), "false"),
    ]
    application_cases = [
        (("publicationPending", "appliedClosure", "delivered", "currentCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "true"),
        (("failedRetained", "appliedClosure", None, "currentCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "true"),
        (("failedRetained", "appliedClosure", "delivered", "currentCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("publicationPending", "appliedClosure", None, "currentCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("publicationPending", "appliedClosure", "wrongDeliveredRequest", "currentCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("publicationPending", "appliedClosure", "delivered", "currentCheckpoint", '"current-context"', '"different-record"', '"durable-queue"'), "false"),
        (("publicationPending", "appliedClosure", "delivered", "currentCheckpoint", '"current-context"', '"accepted-record"', '"different-queue"'), "false"),
        (("publicationPending", None, "delivered", "currentCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("settled", "appliedClosure", "delivered", "currentCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("publicationPending", "appliedClosure", "delivered", "currentCheckpoint", '"newer-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("publicationPending", "refusedAll", "delivered", "queuedCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "true"),
        (("publicationPending", "refusedOnlyFirst", "delivered", "queuedCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("publicationPending", "refusedOutOfOrder", "delivered", "queuedCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("publicationPending", "refusedOther", "delivered", "queuedCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
        (("failedRetained", "retainedQueue", None, "queuedCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "true"),
        (("failedRetained", "retainedOnlyFirst", None, "queuedCheckpoint", '"current-context"', '"accepted-record"', '"durable-queue"'), "false"),
    ]
    for name, cases, fixture_argument_count in (("CheckRestoration", restore_cases, 2),
                                               ("CheckDurableApplication", application_cases, 4),
                                               ("CheckColdReadmission", readmission_cases, 1)):
        flags = ["-instantiate", f"{FIXTURE}::product"]
        for args, _ in cases:
            arguments = [item(arg) for arg in args[:fixture_argument_count]] + list(args[fixture_argument_count:])
            flags.extend(("-analysis", f"{FIXTURE}::{name}({', '.join(arguments)}) {FIXTURE}::product"))
        reports = invoke("sysml", [ROOT / "model"], flags, source)
        assert len(reports) == len(cases), len(reports)
        for (args, expected), report in zip(cases, reports):
            result, = report["values"]
            assert result["value"] == expected, (name, args, result)
        print(f"{name}: {len(cases)} controls passed")


if __name__ == "__main__":
    main()
