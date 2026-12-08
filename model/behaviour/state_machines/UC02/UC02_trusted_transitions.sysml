package SysengUC02TrustedTransitions {
    private import SequenceFunctions::*;
    private import SysengUC02Attempt::CallRoute;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02TrustedLanes::TrustedPlanningLanes;

    abstract state def TrustedPlanningCompletion :> TrustedPlanningLanes {
        doc /* Return to the phase established by the most recent accepted
               result. Refusal or a pre-effect abort leaves that phase intact. */
        transition trustedAdmissionAborted first evaluatingTrusted
            if trustedOrder == PlanningOrderDisposition::operationError then trustedComplete;
        transition trustedWorkSelected first evaluatingTrusted
            if trustedOrder != PlanningOrderDisposition::operationError then awaitingTrustedOutcome;
        transition trustedUnbound first trustedComplete
            if lastAccepted->isEmpty() then awaitingSubmission;
        transition trustedClosedWithRetries first trustedComplete
            if lastAccepted->notEmpty() and lastAccepted.record.closed and queuedRetries->notEmpty() then refuseSettledRetries;
        transition trustedClosed first trustedComplete
            if lastAccepted->notEmpty() and lastAccepted.record.closed and queuedRetries->isEmpty() then closed;
        transition trustedCorrectionPending first trustedComplete
            if lastAccepted->notEmpty() and not lastAccepted.record.closed and
               lastAccepted.pending == CallRoute::correction then awaitingCorrection;
        transition trustedRulesPending first trustedComplete
            if lastAccepted->notEmpty() and not lastAccepted.record.closed and
               lastAccepted.pending == CallRoute::ruleRetry then awaitingRules;
        transition trustedSavePending first trustedComplete
            if lastAccepted->notEmpty() and not lastAccepted.record.closed and
               lastAccepted.pending == CallRoute::saveRetry then awaitingSave;
    }
}
