package SysengUC02TrustedLanes {
    private import SysengUC02TrustedRetryQueue::*;
    private import SysengUC02TrustedRetryIngress::TrustedPlanningRetryIngress;
    private import SysengUC02TrustedEvents::*;
    private import SysengUC02TrustedSettlement::PlanningSettlement;

    abstract state def TrustedPlanningLanes :> TrustedPlanningRetryIngress {
        doc /* Route trusted calls only when the receiver is settled. No
               additional admission starts while an effect remains unproved. */
        state trustedComplete;
        transition finishTrustedOutcome first applyingTrustedOutcome
            if trustedSettlement != PlanningSettlement::effectUnresolved then trustedComplete;
        transition trustedStart first awaitingSubmission accept admission : TrustedPlanningStart
            do action { assign trustedCall := admission; } then evaluatingTrusted;
        transition trustedColdContinuation first awaitingSubmission accept admission : TrustedPlanningContinuation
            do action { assign trustedCall := admission; } then evaluatingTrusted;
        transition trustedCorrection first awaitingCorrection accept admission : TrustedPlanningContinuation
            do action { assign trustedCall := admission; } then evaluatingTrusted;
        transition trustedRuleRetry first awaitingRules accept admission : TrustedPlanningContinuation
            do action { assign trustedCall := admission; } then evaluatingTrusted;
        transition trustedSaveRetry first awaitingSave accept admission : TrustedPlanningContinuation
            if MayAdmitQueuedRetry(admission, queuedRetries, lastAccepted, acceptedIdentity, acceptedPin)
            do action {
                assign queuedRetries := AfterQueuedRetryAdmission(admission, queuedRetries);
                assign trustedCall := admission;
            } then evaluatingTrusted;
        transition trustedClosedRefusal first closed accept admission : TrustedPlanningContinuation
            do action { assign trustedCall := admission; } then evaluatingTrusted;
    }

}
