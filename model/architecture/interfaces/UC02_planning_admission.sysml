package SysengUC02PlanningAdmission {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC02Interface::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02TrustedEvents::*;

    private import SysengUC02SaveCheckpoint::RecordedQueuedPlanningDispatch;

    item def PlanningAdmissionProof {
        doc /* The gateway binds a Planning admission to its actual authenticated
               dispatch and the current owner of the scoped request. Its
               observations come from the independently checked exchanges
               for that invocation. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute ownerIdentity : String;
        attribute requestIdentity : String;
    }

    item def PlanningAdmissionEnvelope {
        doc /* The Planning owner combines its typed event with the gateway's
               matched proof. The event's private lifecycle types stay here. */
        item proof : PlanningAdmissionProof;
        item admission : TrustedPlanningAdmission;
    }

    calc def MatchesPlanningAdmissionDispatch {
        doc /* Match the independently established admissible ownership,
               transport identity, request and fresh invocation before
               delivering the modeled event. */
        in item envelope : PlanningAdmissionEnvelope;
        in item expectedCaller : AuthenticatedCaller;
        in item expectedExchange : EvidenceExchange;
        in item expectedRequest : WorkflowCall;
        in attribute ownerIdentity : String;
        in attribute requestIdentity : String;
        in attribute dispatchVerified : Boolean;
        return attribute matches : Boolean =
            dispatchVerified and expectedExchange.invocationId != "" and expectedExchange.requestId != "" and
            ownerIdentity != "" and requestIdentity != "" and
            expectedCaller.principalId != "" and expectedCaller.projectId != "" and
            envelope.proof.exchange.invocationId == expectedExchange.invocationId and
            envelope.proof.exchange.requestId == expectedExchange.requestId and
            envelope.proof.caller.principalId == expectedCaller.principalId and
            envelope.proof.caller.projectId == expectedCaller.projectId and envelope.proof.caller.role == expectedCaller.role and
            envelope.proof.ownerIdentity == ownerIdentity and envelope.proof.requestIdentity == requestIdentity and
            envelope.admission.invocationId == expectedExchange.invocationId and envelope.admission.requestIdentity == requestIdentity and
            envelope.admission.authenticatedCaller == expectedCaller.principalId and envelope.admission.admittedToOwner and
            envelope.admission.invocationAuthority == PlanningInvocationAuthority::unused and
            envelope.admission.priorEffects == PlanningRequestEffectAuthority::settled and
            MatchesAdmittedPlanningRequest(expectedRequest, envelope.admission, requestIdentity);
    }

    calc def MatchesAdmittedPlanningRequest {
        doc /* Preserve the original typed request while adding owner and
               provider evidence from outside the caller's payload. */
        in item requested : WorkflowCall;
        in item admitted : TrustedPlanningAdmission;
        in attribute requestIdentity : String;
        return attribute matches : Boolean =
            if requested istype StartPlanning and admitted istype TrustedPlanningStart ?
                (requested as StartPlanning).modelRevision == (admitted as TrustedPlanningStart).modelRevision and
                (requested as StartPlanning).scenarioSelections == (admitted as TrustedPlanningStart).scenarioSelections
            else if requested istype ContinuePlanning and admitted istype TrustedPlanningContinuation ?
                (requested as ContinuePlanning).requestId == requestIdentity and
                MatchesAdmittedPlanningCorrections(requested as ContinuePlanning, admitted as TrustedPlanningContinuation)
            else false;
    }

    calc def MatchesAdmittedPlanningCorrections {
        doc /* Compare the exact correction sequence and the paired values. */
        in item requested : PlanningFollowUp;
        in item admitted : PlanningFollowUp;
        return attribute matches : Boolean =
            requested.requestId == admitted.requestId and
            requested.corrections.unresolvedSelection == admitted.corrections.unresolvedSelection and
            requested.corrections.replacementSelection == admitted.corrections.replacementSelection;
    }

    calc def ReadmitOriginalPlanningDispatch {
        doc /* Consume a durably recorded authenticated queue entry only with
               a separately verified new admission exchange. The role and
               exact correction body come from the original retained call. */
        in item original : RecordedQueuedPlanningDispatch;
        in item envelope : PlanningAdmissionEnvelope;
        in item newExchange : EvidenceExchange;
        in attribute ownerIdentity : String;
        in attribute originalAndFreshEvidenceVerified : Boolean;
        return attribute matches : Boolean =
            if original.request istype ContinuePlanning and original.invocationId == newExchange.invocationId ?
                MatchesPlanningAdmissionDispatch(envelope, original.caller, newExchange, original.request,
                    ownerIdentity, (original.request as ContinuePlanning).requestId, originalAndFreshEvidenceVerified)
            else false;
    }
}
