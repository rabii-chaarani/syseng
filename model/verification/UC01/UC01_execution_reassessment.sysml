package SysengUC01DesignVerificationExecutionReassessment {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Workflow::UC01DesignResult;
    private import SysengVerificationExecution::SameSequence;

    item def ReassessmentExpectation {
        doc /* Independent evidence expected for the reassessment portion of the transcript. */
        attribute checks : String[*];
        attribute revalidationPending : String[*] ordered nonunique;
        attribute earlierApproval : String[0..1];
        attribute workingFingerprint : String[0..1];
    }

    calc def MatchesReassessment {
        doc /* Compare the selected reassessment fields with their actual observations. */
        in item reply : UC01DesignResult;
        in item expected : ReassessmentExpectation;
        attribute actualRevalidationPending : String[*] ordered nonunique =
            if reply.stageEvidence->notEmpty() ? (reply.stageEvidence.ledger.revalidate) else ();
        attribute actualEarlierApproval : String =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.feedback->notEmpty() ? (if reply.stageEvidence.feedback.earlierApproval->notEmpty() ? (reply.stageEvidence.feedback.earlierApproval.reviewedOffer.offerId) else "") else "") else "";
        attribute actualWorkingFingerprint : String =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.ledger.working->notEmpty() ? (reply.stageEvidence.ledger.working#(reply.stageEvidence.ledger.working->size()).revision.fingerprint) else "") else "";
        return attribute matches : Boolean = (if expected.checks->includes("revalidationPending") ? SameSequence(actualRevalidationPending, expected.revalidationPending) else true)
            and (if expected.checks->includes("earlierApproval") ? actualEarlierApproval == expected.earlierApproval else true)
            and (if expected.checks->includes("workingFingerprint") ? actualWorkingFingerprint == expected.workingFingerprint else true);
    }
}
