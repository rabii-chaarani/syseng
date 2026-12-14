package SysengUC01InitialScheduleCorrelation {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC01DraftPreparationInterface::UC01DraftStageSchedule;
    private import SysengUC01InitialScheduleEffect::*;
    private import SysengUC01InitialScheduleObservations::*;

    calc def SameFirstNeedsExchange {
        doc /* Match both exact identifiers within the trusted invocation. */
        in item left : EvidenceExchange;
        in item right : EvidenceExchange;
        return attribute same : Boolean = left.invocationId == right.invocationId and left.requestId == right.requestId;
    }

    calc def SameFirstNeedsCaller {
        doc /* Compare the complete authenticated project, principal and role. */
        in item left : AuthenticatedCaller;
        in item right : AuthenticatedCaller;
        return attribute same : Boolean = left.projectId == right.projectId and
            left.principalId == right.principalId and left.role == right.role;
    }

    calc def SameFirstNeedsBase {
        doc /* Compare the project and immutable snapshot/entry projection. */
        in item left : BoundModelSelection;
        in item right : BoundModelSelection;
        return attribute same : Boolean = left.scope.projectId == right.scope.projectId and
            left.scope.snapshotId == right.scope.snapshotId and left.modelEntry == right.modelEntry;
    }

    calc def SameFirstNeedsSchedule {
        doc /* Compare the exact ordered stage and pending values. */
        in item left : UC01DraftStageSchedule;
        in item right : UC01DraftStageSchedule;
        return attribute same : Boolean = left.effectiveOrder == right.effectiveOrder and
            left.pendingStages == right.pendingStages and left.finalStage == right.finalStage;
    }

    calc def MatchesFirstNeedsPreflight {
        doc /* Keep the trusted read tied to the complete admitted interview
               and require the same project and a fresh proposal exchange. */
        in item interview : FirstNeedsOrderObservations;
        in item current : FirstNeedsPreflight[0..1];
        return attribute matches : Boolean = current->notEmpty() and
            interview.caller.role == CallerRole::agent and interview.caller.projectId != "" and interview.caller.principalId != "" and
            interview.exchange.invocationId != "" and interview.exchange.requestId != "" and
            SameFirstNeedsExchange(interview.exchange, current.interview.exchange) and
            SameFirstNeedsCaller(interview.caller, current.interview.caller) and
            interview.admittedAttemptId != "" and interview.admittedAttemptId == current.interview.admittedAttemptId and
            interview.interviewFingerprint != "" and interview.interviewFingerprint == current.interview.interviewFingerprint and
            current.proposalExchange.invocationId == interview.exchange.invocationId and
            current.proposalExchange.requestId != "" and current.proposalExchange.requestId != interview.exchange.requestId and
            current.effectId != "" and current.firstStateVersion != "" and current.policyRevision != "" and
            current.proofId != "" and current.proofRevision != "" and
            current.base.scope.projectId == interview.caller.projectId and
            current.base.scope.snapshotId != "" and current.base.modelEntry != "";
    }

    calc def ProposeFirstNeedsSchedule {
        doc /* Propose only the selected approved default. Final validation
               remains in the effective order and outside pending review. */
        in item selection : FirstNeedsPreflight;
        in attribute effectiveOrder : String[1..*] ordered;
        return item proposal : UC01FirstNeedsProposal = new UC01FirstNeedsProposal(
            exchange = selection.proposalExchange,
            effectId = selection.effectId,
            schedule = new UC01DraftStageSchedule(effectiveOrder = effectiveOrder, finalStage = "Final validation",
                pendingStages = effectiveOrder->select { in stage : String; stage != "Final validation" }));
    }

    calc def MatchesFirstNeedsAttempt {
        doc /* A suppression or receipt outer envelope applies only to its
               exact staged effect, exchange and proposed ordered schedule. */
        in item proposal : UC01FirstNeedsProposal;
        in item observation : FirstNeedsWriterObservation[0..1];
        return attribute matches : Boolean = observation->notEmpty() and
            SameFirstNeedsExchange(proposal.exchange, observation.attempted.exchange) and
            proposal.effectId == observation.attempted.effectId and
            SameFirstNeedsSchedule(proposal.schedule, observation.attempted.schedule);
    }

    calc def MatchesFirstNeedsOriginal {
        doc /* Correlate the private Gateway-retained key with the exact
               current preflight and proposed schedule. */
        in item preflight : FirstNeedsPreflight;
        in item proposal : UC01FirstNeedsProposal;
        in item key : UC01FirstNeedsEffectKey[0..1];
        return attribute matches : Boolean = key->notEmpty() and
            SameFirstNeedsExchange(proposal.exchange, key.exchange) and proposal.effectId == key.effectId and
            SameFirstNeedsCaller(preflight.interview.caller, key.caller) and
            preflight.interview.admittedAttemptId == key.admittedAttemptId and
            preflight.interview.interviewFingerprint == key.interviewFingerprint and
            SameFirstNeedsSchedule(proposal.schedule, key.schedule) and SameFirstNeedsBase(preflight.base, key.base) and
            preflight.proofId == key.proofId and preflight.proofRevision == key.proofRevision and
            preflight.policyRevision == key.policyRevision and key.reservationId != "";
    }

    calc def SameFirstNeedsKey {
        doc /* Compare complete historical effect and signed scope identities. */
        in item left : UC01FirstNeedsEffectKey;
        in item right : UC01FirstNeedsEffectKey;
        return attribute same : Boolean = SameFirstNeedsExchange(left.exchange, right.exchange) and
            SameFirstNeedsCaller(left.caller, right.caller) and left.effectId == right.effectId and
            left.admittedAttemptId == right.admittedAttemptId and left.interviewFingerprint == right.interviewFingerprint and
            SameFirstNeedsSchedule(left.schedule, right.schedule) and SameFirstNeedsBase(left.base, right.base) and
            left.proofId == right.proofId and left.proofRevision == right.proofRevision and
            left.reservationId == right.reservationId and left.policyRevision == right.policyRevision;
    }
}
