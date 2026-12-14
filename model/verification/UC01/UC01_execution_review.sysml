package SysengUC01DesignVerificationExecutionReview {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Workflow::UC01DesignResult;
    private import SysengVerificationExecution::SameSequence;

    item def ReviewExpectation {
        doc /* Independent evidence expected for the review portion of the transcript. */
        attribute checks : String[*];
        attribute reportedDenial : Boolean[0..1];
        attribute recipients : Integer[0..1];
        attribute affectedElements : String[*] ordered nonunique;
        attribute reviewOfferId : String[0..1];
        attribute approvedFingerprint : String[0..1];
        attribute findingRules : String[*] ordered nonunique;
    }

    calc def MatchesReview {
        doc /* Compare the selected review fields with their actual observations. */
        in item reply : UC01DesignResult;
        in item expected : ReviewExpectation;
        attribute actualReportedDenial : Boolean =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.lastReview->notEmpty() ? (if reply.stageEvidence.lastReview.editEvidence->notEmpty() ? (reply.stageEvidence.lastReview.editEvidence.reportedToAgent) else false) else false) else false;
        attribute actualRecipients : Integer =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.lastReview->notEmpty() ? (if reply.stageEvidence.lastReview.checkEvidence->notEmpty() ? (reply.stageEvidence.lastReview.checkEvidence.recipients->size()) else 0) else 0) else 0;
        attribute actualAffectedElements : String[*] ordered nonunique =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.lastReview->notEmpty() ? (if reply.stageEvidence.lastReview.checkEvidence->notEmpty() ? (if reply.stageEvidence.lastReview.checkEvidence.findings->notEmpty() ? (reply.stageEvidence.lastReview.checkEvidence.findings#(1).affectedElements) else ()) else ()) else ()) else ();
        attribute actualReviewOfferId : String =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.lastReview->notEmpty() ? (if reply.stageEvidence.lastReview.offered->notEmpty() ? (reply.stageEvidence.lastReview.offered.offerId) else "") else "") else "";
        attribute actualApprovedFingerprint : String =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.lastReview->notEmpty() ? (if reply.stageEvidence.lastReview.offered->notEmpty() ? (reply.stageEvidence.lastReview.offered.draft.revision.fingerprint) else "") else "") else "";
        attribute actualFindingRules : String[*] ordered nonunique =
            if reply.stageEvidence->notEmpty() ? (if reply.stageEvidence.lastReview->notEmpty() ? (if reply.stageEvidence.lastReview.checkEvidence->notEmpty() ? (reply.stageEvidence.lastReview.checkEvidence.findings.rule) else ()) else ()) else ();
        return attribute matches : Boolean = (if expected.checks->includes("reportedDenial") ? actualReportedDenial == expected.reportedDenial else true)
            and (if expected.checks->includes("recipients") ? actualRecipients == expected.recipients else true)
            and (if expected.checks->includes("affectedElements") ? SameSequence(actualAffectedElements, expected.affectedElements) else true)
            and (if expected.checks->includes("reviewOfferId") ? actualReviewOfferId == expected.reviewOfferId else true)
            and (if expected.checks->includes("approvedFingerprint") ? actualApprovedFingerprint == expected.approvedFingerprint else true)
            and (if expected.checks->includes("findingRules") ? SameSequence(actualFindingRules, expected.findingRules) else true);
    }
}
