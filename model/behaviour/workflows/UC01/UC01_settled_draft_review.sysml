package SysengUC01SettledDraftReview {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Stage::*;
    private import SysengUC01Ledger::*;

    item def UC01SettledDraftReview {
        doc /* Design Control's internal continuation after one governed commit and exact
               independent source readback. Nothing in the agent proposal supplies this. */
        attribute designVersion : String;
        item candidate : UC01Draft;
        item review : UC01StageReview;
    }

    calc def MatchesPreparedCommit {
        doc /* The already prepared validation attempt still belongs to the current,
               independently read back committed draft and has not been registered. */
        in ref settled : UC01SettledDraftReview;
        in ref call : UC01ReviewCall;
        ref currentDraft : UC01Draft[0..1] = DraftAtStage(settled.review.current.working, call.expectedStage);
        return attribute matches : Boolean =
            HasText(settled.designVersion) and
            settled.candidate.revision.stageName == call.expectedStage and
            SameRevision(settled.candidate.revision, call.plan.candidate.revision) and
            currentDraft->notEmpty() and SameRevision(currentDraft.revision, settled.candidate.revision) and
            InputsAreApproved(settled.candidate, settled.review.current, call.order) and
            HasText(call.plan.validation.attemptId) and
            not settled.review.current.attemptIds->includes(call.plan.validation.attemptId) and
            call.plan.validation.sequence > settled.review.current.lastValidationSequence;
    }
}
