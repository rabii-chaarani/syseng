package SysengUC02TrustedRetryIngress {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::exists;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02TrustedEvents::TrustedPlanningContinuation;
    private import SysengUC02TrustedOwner::MatchesAcceptedOwner;
    private import SysengUC02TrustedRetryQueue::*;

    calc def RetrySubmissionFor {
        doc /* Retain the authenticated submission while acquiring its
               observations only when that request takes its turn. */
        in item call : TrustedPlanningContinuation;
        return item submitted : TrustedPlanningRetryRequest = new TrustedPlanningRetryRequest(
            invocationId = call.invocationId, requestIdentity = call.requestIdentity,
            authenticatedCaller = call.authenticatedCaller, boundToOwner = call.admittedToOwner);
    }

    calc def HoldAtSettledOwner {
        doc /* A rejected dispatch cannot replace the accepted owner. */
        in item submitted : TrustedPlanningRetryRequest;
        in item accepted : PlanningCallResult[0..1];
        in item pending : TrustedPlanningRetryRequest[*];
        in attribute consumed : String[*];
        return attribute hold : Boolean =
            if accepted->isEmpty() or accepted.record->isEmpty() ? false else
            submitted.boundToOwner and submitted.invocationId != "" and
            submitted.requestIdentity == accepted.requestId and submitted.authenticatedCaller == accepted.recipient and
            not consumed->includes(submitted.invocationId) and
            not pending->exists { in queued : TrustedPlanningRetryRequest; queued.invocationId == submitted.invocationId };
    }

    abstract state def TrustedPlanningRetryIngress :> TrustedPlanningRetryQueue {
        doc /* New authenticated arrivals must survive the interval between
               settlement and re-admission of an already queued retry. */
        transition queueBetweenEffects first awaitingSave accept submitted : TrustedPlanningRetryRequest
            if HoldAtSettledOwner(submitted, lastAccepted, queuedRetries, consumedInvocations)
            do action { assign queuedRetries := (queuedRetries, submitted); } then awaitingSave;
        transition deferNewAdmission first awaitingSave accept supplied : TrustedPlanningContinuation
            if queuedRetries->notEmpty() and MatchesAcceptedOwner(supplied, lastAccepted, acceptedIdentity, acceptedPin) and
               HoldAtSettledOwner(RetrySubmissionFor(supplied), lastAccepted, queuedRetries, consumedInvocations)
            do action { assign queuedRetries := (queuedRetries, RetrySubmissionFor(supplied)); } then awaitingSave;
        transition refusePostClosureRetry first closed accept submitted : TrustedPlanningRetryRequest
            if HoldAtSettledOwner(submitted, lastAccepted, queuedRetries, consumedInvocations)
            do action { assign queuedRetries := (queuedRetries, submitted); } then refuseSettledRetries;
    }
}
