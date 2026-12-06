package SysengUC02TrustedRetryQueue {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC02TrustedApplication::TrustedPlanningApplication;
    private import SysengUC02TrustedEvents::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02TrustedOwner::MatchesAcceptedOwner;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;

    item def TrustedPlanningRetryRequest {
        doc /* An authenticated submission to the current request owner.
               Admission and current evidence follow when the owner settles. */
        attribute invocationId : String;
        attribute requestIdentity : String;
        attribute authenticatedCaller : String;
        attribute boundToOwner : Boolean;
    }

    item def TrustedQueuedPlanningRefusal {
        doc /* Address a queued invocation after accepted closure. */
        attribute invocationId : String;
        attribute requestIdentity : String;
        attribute recipient : String;
    }

    calc def HoldPlanningRetry {
        doc /* Queue a distinct submission without admitting another effect. */
        in item incoming : TrustedPlanningRetryRequest;
        in item current : TrustedPlanningAdmission[0..1];
        in item pending : TrustedPlanningRetryRequest[*];
        in attribute consumed : String[*];
        return attribute hold : Boolean =
            if current->isEmpty() ? false else
            incoming.boundToOwner and incoming.invocationId != "" and
            incoming.invocationId != current.invocationId and
            incoming.requestIdentity == current.requestIdentity and
            incoming.authenticatedCaller == current.authenticatedCaller and
            not consumed->includes(incoming.invocationId) and
            not pending->exists { in queued : TrustedPlanningRetryRequest; queued.invocationId == incoming.invocationId };
    }

    calc def MayAdmitQueuedRetry {
        doc /* Match previously queued authority against the fresh admission. */
        in item admission : TrustedPlanningContinuation;
        in item pending : TrustedPlanningRetryRequest[*];
        in item accepted : PlanningCallResult[0..1];
        in attribute acceptedIdentity : String[0..1];
        in attribute acceptedPin : String[0..1];
        return attribute allowed : Boolean = pending->isEmpty() or
            (MatchesAcceptedOwner(admission, accepted, acceptedIdentity, acceptedPin) and
             pending->exists { in queued : TrustedPlanningRetryRequest;
                queued.invocationId == admission.invocationId and queued.requestIdentity == admission.requestIdentity and
                queued.authenticatedCaller == admission.authenticatedCaller });
    }

    calc def AfterQueuedRetryAdmission {
        doc /* Remove the exact submission now in the admitted sequence. */
        in item admission : TrustedPlanningContinuation;
        in item pending : TrustedPlanningRetryRequest[*];
        return item remaining : TrustedPlanningRetryRequest[*] =
            pending->select { in queued : TrustedPlanningRetryRequest; queued.invocationId != admission.invocationId };
    }

    abstract state def TrustedPlanningRetryQueue :> TrustedPlanningApplication {
        doc /* Hold authenticated retry submissions until the first effect settles.
               An admitted retry must use observations obtained after settlement. */
        item queuedRetries : TrustedPlanningRetryRequest[*] = ();
        item queuedRefusals : TrustedQueuedPlanningRefusal[*] = ();
        state refuseSettledRetries {
            entry action reportRefusals {
                assign queuedRefusals := (queuedRefusals, queuedRetries->collect { in queued : TrustedPlanningRetryRequest;
                    new TrustedQueuedPlanningRefusal(invocationId = queued.invocationId,
                        requestIdentity = queued.requestIdentity, recipient = queued.authenticatedCaller) });
                assign consumedInvocations := (consumedInvocations, queuedRetries.invocationId);
                assign queuedRetries := ();
            }
        }

        transition queueDuringEffect first awaitingTrustedOutcome accept submitted : TrustedPlanningRetryRequest
            if trustedOrder == PlanningOrderDisposition::saveRetainedCandidate and HoldPlanningRetry(submitted, trustedCall, queuedRetries, consumedInvocations)
            do action { assign queuedRetries := (queuedRetries, submitted); } then awaitingTrustedOutcome;
        transition queueDuringReconciliation first reconcilingTrustedEffect accept submitted : TrustedPlanningRetryRequest
            if trustedOrder == PlanningOrderDisposition::saveRetainedCandidate and HoldPlanningRetry(submitted, trustedCall, queuedRetries, consumedInvocations)
            do action { assign queuedRetries := (queuedRetries, submitted); } then reconcilingTrustedEffect;
        transition settledRetryRefusals first refuseSettledRetries then closed;
    }
}
