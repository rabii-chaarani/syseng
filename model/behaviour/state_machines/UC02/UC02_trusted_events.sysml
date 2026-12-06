package SysengUC02TrustedEvents {
    private import ScalarValues::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Observations::PlanningWorkflowObservations;
    private import SysengUC02TrustedSettlement::TrustedPlanningSettlementEvidence;

    enum def PlanningInvocationAuthority {
        doc /* Independently established owner state for an invocation,
               including after the receiver has been reconstructed. */
        enum unused;
        enum alreadyUsed;
        enum effectUnresolved;
        enum unestablished;
    }

    enum def PlanningRequestEffectAuthority {
        doc /* Independent evidence for the request ID as a whole, including
               pending effects of other invocations and before cold recovery. */
        enum settled;
        enum unresolved;
        enum unestablished;
    }

    abstract item def TrustedPlanningAdmission :> PlanningCall {
        doc /* An internal event for the independently admitted request and
               its current owning sequence. Stage 7 supplies the binding
               from authenticated provider observations. */
        attribute invocationId : String;
        attribute requestIdentity : String;
        attribute authenticatedCaller : String;
        attribute admittedToOwner : Boolean;
        attribute priorEffects : PlanningRequestEffectAuthority default = PlanningRequestEffectAuthority::unestablished;
        attribute invocationAuthority : PlanningInvocationAuthority default = PlanningInvocationAuthority::unestablished;
        item observations : PlanningWorkflowObservations;
        item recoveredAccepted : PlanningCallResult[0..1];
        attribute recoveredStateIdentity : String[0..1];
    }

    item def TrustedPlanningStart :> NewPlanningCall, TrustedPlanningAdmission {
        doc /* Issued only for the fresh request's owning receiver. */
    }

    item def TrustedPlanningContinuation :> PlanningFollowUp, TrustedPlanningAdmission {
        doc /* Continues one settled, authenticated request sequence. */
    }

    item def TrustedPlanningOutcomeObserved {
        doc /* Relate the observed outcome to the exact current invocation.
               An accepted-state identity is established independently. */
        attribute invocationId : String;
        attribute acceptedStateIdentity : String[0..1];
        item evidence : TrustedPlanningSettlementEvidence;
    }

    item def TrustedPlanningOperationError {
        doc /* Report an attributable operation error to the admitted caller
               without presenting a planning reply or accepting a record. */
        attribute invocationId : String;
        attribute recipient : String;
        attribute requestIdentity : String;
    }
}
