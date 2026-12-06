package SysengUC02SaveOwnerReceipt {
    private import ScalarValues::*;
    private import SysengRecordsInterface::StoreReceipt;
    private import SysengUC02SaveEvidence::VerifiedPlanningSaveDisposition;
    private import SequenceFunctions::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::CallRoute;
    private import SysengUC02TrustedSelection::*;
    private import SysengUC02TrustedPlanEquality::SamePlanningPlan;
    private import SysengUC02TrustedEvents::TrustedPlanningOutcomeObserved;
    private import SysengUC02TrustedSettlement::*;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02StoreReceiptChecks::MatchRetainedPlanningStoreResult;

    calc def PlanningSaveEffectForOwner {
        doc /* The gateway classifies the store and publication evidence
               before projecting the correlated owner event. An absent or
               conflicting reply or accepted identity remains unresolved. */
        in item current : PlanningSaveEffectState;
        in item intent : TrustedPlanningSaveIntent;
        in item receipt : StoreReceipt[0..1];
        in attribute authorityVerified : Boolean;
        in attribute ownerPin : String[0..1];
        in item reply : PlanningCallResult[0..1];
        in attribute acceptedIdentity : String[0..1];
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        in item published : PlanningReplyPublicationEvidence[0..1];
        ref expected : PlanningSaveExchange = current.expected;
        attribute disposition : PlanningSaveEvidenceDisposition =
            if receipt->isEmpty() or receipt.planningResult->isEmpty() ?
                PlanningSaveEvidenceDisposition::unresolved
            else VerifiedPlanningSaveDisposition(expected, receipt,
                MatchRetainedPlanningStoreResult(current, receipt.planningResult, authorityVerified),
                current.effectUnsettled, diagnostic, published);
        attribute outcome : PlanningEffectObservation =
            if reply->isEmpty() or acceptedIdentity->isEmpty() or acceptedIdentity == "" ?
                PlanningEffectObservation::effectUnestablished
            else if expected.pinnedRevisionKey != ownerPin or not MatchesOwnerSavePayload(expected, intent, reply) ?
                PlanningEffectObservation::effectUnestablished
            else if disposition == PlanningSaveEvidenceDisposition::failedSaveConfirmed and diagnostic->notEmpty() and
                    reply.outcome == "saveBlocker" and not reply.record.closed and reply.pending == CallRoute::saveRetry and
                    reply.returnedPlan->isEmpty() and reply.details->includes(diagnostic.originalDetail) ?
                PlanningEffectObservation::failedSaveConfirmed
            else if disposition == PlanningSaveEvidenceDisposition::savedAndReturnedConfirmed and published->notEmpty() and
                    acceptedIdentity == published.acceptedStateIdentity and reply.outcome == "plan" and reply.record.closed and
                    reply.returnedPlan->notEmpty() and published.deliveredPlan->notEmpty() and
                    SamePlanningPlan(reply.returnedPlan, intent.candidate) and SamePlanningPlan(published.deliveredPlan, intent.candidate) ?
                PlanningEffectObservation::savedAndReturnedConfirmed
            else PlanningEffectObservation::effectUnestablished;
        return item result : TrustedPlanningOutcomeObserved = new TrustedPlanningOutcomeObserved(
            invocationId = expected.exchange.invocationId,
            acceptedStateIdentity = if outcome == PlanningEffectObservation::effectUnestablished ? () else acceptedIdentity,
            evidence = new TrustedPlanningSettlementEvidence(boundToAdmittedInvocation = true, observation = outcome,
                reply = if outcome == PlanningEffectObservation::effectUnestablished ? () else reply,
                reportableBlocker = if outcome == PlanningEffectObservation::failedSaveConfirmed ?
                    new ReportableSaveBlocker(originalText = diagnostic.originalDetail, boundToReviewedReceipt = true) else ()));
    }

    calc def MatchesOwnerSavePayload {
        doc /* Check the exact owner intent alongside receipt attribution.
               Match the retained inputs and every ordered task before
               the gateway can issue a settled owner event. */
        in item expected : PlanningSaveExchange;
        in item intent : TrustedPlanningSaveIntent;
        in item reply : PlanningCallResult;
        return attribute matches : Boolean =
            if reply.record->isEmpty() or reply.record.plan->isEmpty() ? false else
            expected.exchange.invocationId == intent.invocationId and
            reply.recipient == expected.caller.principalId and reply.requestId == expected.planningRequestId and
            intent.record.callerId == expected.caller.principalId and intent.record.requestId == expected.planningRequestId and
            MatchesAcceptedPlanningInputs(reply.record, intent.record) and SamePlanningPlan(reply.record.plan, intent.candidate);
    }
}
