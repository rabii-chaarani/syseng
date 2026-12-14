package SysengUC14VerificationExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC14Workflow::*;
    private import SysengUC14VerificationExamples::*;
    private import SysengUC14VerificationExecutionComparison::RepliesMatch;

    abstract analysis def ExerciseWorkflow {
        doc /* Observe the modeled evidence and the receipts for exact submitted drafts. */
        subject system : Syseng;
        in item example : VerificationExample;
        out item observedReply : ReplyObservation;
        out attribute observedRevision : String[*];
        out attribute observedCitations : String[*];
        out attribute observedStatuses : String[*] ordered nonunique;
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : ModelExistingCodebaseWorkflow {
            in item :>> examination = example.examination;
            in item :>> submissions = example.submissions;
        }
        then action endScope {
            assign observedReply := new ReplyObservation(
                hasEvidence = exercise.evidence->notEmpty(),
                revision = if exercise.evidence->notEmpty() ? exercise.evidence.snapshotId else (),
                scopeName = if exercise.evidence->notEmpty() ? exercise.evidence.scope else (),
                citations = if exercise.evidence->notEmpty() ? exercise.evidence.citedEvidence else (),
                gaps = if exercise.evidence->notEmpty() ? exercise.evidence.gaps else (),
                reasons = exercise.clarification,
                receiptCount = exercise.presentations->size(),
                drafts = exercise.presentations.contents,
                statuses = exercise.presentations.status,
                findings = exercise.presentations.findings,
                blockers = exercise.presentations.blocker);
            assign observedRevision := observedReply.revision;
            assign observedCitations := observedReply.citations;
            assign observedStatuses := observedReply.statuses;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if RepliesMatch(observedReply, example.expected)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
