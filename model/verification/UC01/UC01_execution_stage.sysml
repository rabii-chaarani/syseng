package SysengUC01DesignVerificationExecutionStage {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Workflow::UC01DesignResult;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengVerificationExecution::SameSequence;

    item def StageExpectation {
        doc /* Independent evidence expected for the stage portion of the transcript. */
        attribute checks : String[*];
        attribute decision : UC01Outcome[0..1];
        attribute reason : String[0..1];
        attribute approvalKeys : String[*] ordered nonunique;
        attribute workingKeys : String[*] ordered nonunique;
        attribute pending : String[*] ordered nonunique;
    }

    calc def MatchesStage {
        doc /* Compare the selected stage fields with their actual observations. */
        in item reply : UC01DesignResult;
        in item expected : StageExpectation;
        attribute actualDecision : UC01Outcome =
            reply.outcome;
        attribute actualReason : String =
            reply.reason;
        attribute actualApprovalKeys : String[*] ordered nonunique =
            if reply.stageEvidence->notEmpty() ? (reply.stageEvidence.ledger.approved->collect {
            in approval : UC01ApprovedDraft; approval.reviewedOffer.draft.revision.revisionKey
        }) else ();
        attribute actualWorkingKeys : String[*] ordered nonunique =
            if reply.stageEvidence->notEmpty() ? (reply.stageEvidence.ledger.working->collect {
            in draft : UC01Draft; draft.revision.revisionKey
        }) else ();
        attribute actualPending : String[*] ordered nonunique =
            if reply.stageEvidence->notEmpty() ? (reply.stageEvidence.pending) else ();
        return attribute matches : Boolean = (if expected.checks->includes("decision") ? actualDecision == expected.decision else true)
            and (if expected.checks->includes("reason") ? actualReason == expected.reason else true)
            and (if expected.checks->includes("approvalKeys") ? SameSequence(actualApprovalKeys, expected.approvalKeys) else true)
            and (if expected.checks->includes("workingKeys") ? SameSequence(actualWorkingKeys, expected.workingKeys) else true)
            and (if expected.checks->includes("pending") ? SameSequence(actualPending, expected.pending) else true);
    }
}
