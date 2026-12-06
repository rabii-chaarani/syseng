package SysengUC02TrustedOwner {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Observations::ScopedPlanningObservation;
    private import SysengUC02ScopedLookup::EstablishedScopedView;
    private import SysengUC02TrustedEvents::*;
    private import SysengUC02Continuations::PlanningContinuations;
    private import SysengUC02TrustedSelection::MatchesAcceptedPlanningCandidate;

    abstract state def TrustedPlanningMemory :> PlanningContinuations {
        doc /* Request-local accepted identity, immutable pin and invocation history. */
        attribute acceptedIdentity : String[0..1];
        attribute acceptedPin : String[0..1];
        attribute consumedInvocations : String[*] = ();
    }

    calc def MatchesAcceptedOwner {
        doc /* A live receiver trusts only its own accepted state identity. A
               cold receiver may use an independently scoped recovery. */
        in item call : TrustedPlanningAdmission;
        in item accepted : PlanningCallResult[0..1];
        in attribute acceptedIdentity : String[0..1];
        in attribute acceptedPin : String[0..1];
        return attribute matches : Boolean =
            if not call.admittedToOwner or call.invocationAuthority != PlanningInvocationAuthority::unused or
                    call.priorEffects != PlanningRequestEffectAuthority::settled or call.invocationId == "" or
                    call.requestIdentity == "" or call.authenticatedCaller == "" ? false else
            if call istype TrustedPlanningStart ?
                accepted->isEmpty() and call.recoveredAccepted->isEmpty()
            else if (call as TrustedPlanningContinuation).requestId != call.requestIdentity ? false else
            if accepted->notEmpty() ?
                call.recoveredAccepted->isEmpty() and MatchesHeldIdentity(call, accepted, acceptedIdentity, acceptedPin)
            else MatchesVerifiedRecovery(call);
    }

    calc def MatchesHeldIdentity {
        doc /* A current receiver compares the live view to what it owns. */
        in item call : TrustedPlanningAdmission;
        in item accepted : PlanningCallResult;
        in attribute acceptedIdentity : String[0..1];
        in attribute acceptedPin : String[0..1];
        return attribute matches : Boolean =
            if not EstablishedScopedView(call.observations.live) or
               call.observations.live.record->isEmpty() or accepted.record->isEmpty() or
               acceptedIdentity->isEmpty() ? false else
            acceptedIdentity != "" and call.observations.live.acceptedStateIdentity == acceptedIdentity and
            accepted.requestId == call.requestIdentity and accepted.recipient == call.authenticatedCaller and
            MatchesAcceptedPhase(accepted, call.observations.live) and
            (accepted.record.closed or acceptedPin->isEmpty() or
             call.observations.live.pinnedRevisionKey == acceptedPin);
    }

    calc def MatchesVerifiedRecovery {
        doc /* An unbound receiver can refuse a verified missing request.
               It may otherwise restore only the matching accepted record. */
        in item call : TrustedPlanningAdmission;
        return attribute matches : Boolean =
            if not EstablishedScopedView(call.observations.live) or call.observations.live.record->notEmpty() or
               not EstablishedScopedView(call.observations.durable) ? false else
            if call.observations.durable.record->isEmpty() ? call.recoveredAccepted->isEmpty() else
            if call.recoveredAccepted->isEmpty() or call.recoveredAccepted.record->isEmpty() or
               call.recoveredStateIdentity->isEmpty() ? false else
            call.recoveredStateIdentity != "" and
            call.recoveredStateIdentity == call.observations.durable.acceptedStateIdentity and
            call.recoveredAccepted.requestId == call.requestIdentity and
            call.recoveredAccepted.recipient == call.authenticatedCaller and
            call.observations.durable.record.requestId == call.requestIdentity and
            call.observations.durable.record.callerId == call.authenticatedCaller and
            MatchesAcceptedPhase(call.recoveredAccepted, call.observations.durable);
    }

    calc def MatchesAcceptedPhase {
        doc /* The owning reply and the independent observation must agree
               on the accepted inputs, candidate and lifecycle phase. */
        in item retained : PlanningCallResult;
        in item observed : ScopedPlanningObservation;
        return attribute matches : Boolean =
            MatchesAcceptedPlanningCandidate(retained.record, observed.record) and
            retained.record.closed == observed.record.closed and
            (observed.record.closed or retained.pending == observed.pending);
    }
}
