package SysengUC01Approve {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;

    action def AcceptStageApproval {
        doc /* Accepts only the engineer's explicit response to the emitted draft offer. */
        in item presented : UC01ApprovalOffer;
        in item answer : UC01ApprovalReply[0..1] default = ();
        out item acceptedApproval : UC01ApprovedDraft[0..1] = ();
        out attribute withheldDecision : Boolean = false;
        out attribute answerOutcome : UC01Outcome = UC01Outcome::question;
        out attribute answerReason : String = "";

        first start;
        then action compareOffer {
            assign acceptedApproval := ();
            assign withheldDecision := false;
            assign answerOutcome := if answer->isEmpty() ? UC01Outcome::question else UC01Outcome::rejected;
            assign answerReason := if answer->isEmpty() ? "awaiting an engineer response" else
                "the response is not for this engineer's current draft offer";
        }
        then decide approvalRoute;
        if HasText(presented.offerId) and DraftIsIdentified(presented.draft) and answer->exists {
            in reply : UC01ApprovalReply;
            reply.responder == UC01Actor::engineer and reply.offerId == presented.offerId and
                reply.draftId == presented.draft.draftId
        } then decisionRoute;
        else rejectResponse;

        decide decisionRoute;
        if answer.choice == UC01Decision::approve then recordApproval;
        if answer.choice == UC01Decision::withhold then recordWithholding;
        else rejectResponse;

        action recordApproval {
            assign acceptedApproval := new UC01ApprovedDraft(reviewedOffer = presented);
            assign answerOutcome := UC01Outcome::accepted;
            assign answerReason := "";
        } then done;
        action recordWithholding {
            assign withheldDecision := true;
            assign answerOutcome := UC01Outcome::question;
            assign answerReason := "approval was withheld";
        } then done;
        action rejectResponse; then done;
    }
}

package SysengUC01Review {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01Stage::*;
    private import SysengUC01Preparation::*;
    private import SysengUC01Edit::PrepareAgentEdit;
    private import SysengUC01Reassessment::ReassessDependentDrafts;
    private import SysengUC01Checks::ValidateDraftForReview;
    private import SysengUC01Approve::AcceptStageApproval;

    action def ReviewCurrentStage {
        doc /* Orders draft work, authorized commit, invalidation, validation and approval. */
        in item reviewCall : UC01ReviewCall;
        out item stageReview : UC01StageReview;
        out item preparedCandidate : UC01Draft;

        action edit : PrepareAgentEdit {
            in item :>> proposed = reviewCall.plan.edit;
        }
        action commit : ReassessDependentDrafts {
            in item :>> previousLedger = stageReview.current;
            in item :>> committedDraft = preparedCandidate;
            in item :>> reopened = reviewCall.reopened;
            in attribute :>> selectedOrder = reviewCall.order;
        }
        action validate : ValidateDraftForReview {
            in item :>> candidate = preparedCandidate;
            in item :>> validation = reviewCall.plan.validation;
        }
        action approve : AcceptStageApproval {
            in item :>> presented = stageReview.offered;
            in item :>> answer = reviewCall.plan.reply;
        }
        action prepareStage {
            // The author observes the first draft with this capture and later drafts with the approved read-set.
            assign preparedCandidate := new UC01Draft(
                draftId = reviewCall.plan.candidate.draftId, revision = reviewCall.plan.candidate.revision,
                slices = reviewCall.plan.candidate.slices, inputs = reviewCall.plan.candidate.inputs,
                inputsObserved = reviewCall.plan.candidate.inputsObserved,
                needsBasis = if reviewCall.expectedStage == reviewCall.order#(1) ? reviewCall.capturedNeeds else (),
                authoringMaterial = reviewCall.plan.discussion.material);
            assign stageReview := new UC01StageReview(
                outcome = UC01Outcome::blocked, reason = DraftPreparationBlocker(reviewCall),
                current = new UC01ReviewLedger(working = reviewCall.current.working,
                    approved = reviewCall.current.approved, revalidate = reviewCall.current.revalidate,
                    committedKeys = reviewCall.current.committedKeys, attemptIds = reviewCall.current.attemptIds,
                    lastValidationSequence = reviewCall.current.lastValidationSequence),
                editEvidence = (), checkEvidence = (), offered = (), withheld = false, affectedStages = ());
            if stageReview.reason == "" {
                assign stageReview.reason := StageQuestion(reviewCall.plan.discussion);
                if stageReview.reason != "" {
                    assign stageReview.outcome := UC01Outcome::question;
                }
            }
        }
        action reportEditFailure {
            assign stageReview.editEvidence := edit.editResult;
            assign stageReview.outcome := edit.editResult.outcome;
            assign stageReview.reason := edit.editResult.reason;
        } then done;
        action recordCommit {
            assign stageReview.editEvidence := edit.editResult;
            assign stageReview.current := commit.updatedLedger;
            assign stageReview.affectedStages := commit.affectedStages;
        }
        action observeCommittedDraft {
            assign stageReview.current.working := (stageReview.current.working->select {
                in draft : UC01Draft;
                draft.revision.stageName != reviewCall.expectedStage
            }, preparedCandidate);
        }
        action registerAttempt {
            assign stageReview.current.attemptIds := (stageReview.current.attemptIds,
                reviewCall.plan.validation.attemptId);
            assign stageReview.current.lastValidationSequence := reviewCall.plan.validation.sequence;
        }
        action reportValidationFailure {
            assign stageReview.checkEvidence := validate.checkResult;
            assign stageReview.outcome := validate.checkResult.outcome;
            assign stageReview.reason := validate.checkResult.reason;
        } then done;
        action issueOffer {
            assign stageReview.checkEvidence := validate.checkResult;
            assign stageReview.offered := new UC01ApprovalOffer(
                offerId = reviewCall.plan.validation.attemptId, draft = preparedCandidate);
        }
        action recordApprovalResult {
            assign stageReview.withheld := approve.withheldDecision;
            assign stageReview.reason := approve.answerReason;
            if approve.acceptedApproval->isEmpty() {
                assign stageReview.outcome := approve.answerOutcome;
            } else {
                assign stageReview.current.approved := (stageReview.current.approved, approve.acceptedApproval);
                assign stageReview.current.revalidate := stageReview.current.revalidate->select {
                    in pendingStage : String;
                    pendingStage != reviewCall.expectedStage
                };
                assign stageReview.outcome := UC01Outcome::accepted;
            }
        } then done;

        first start;
        then prepareStage;
        succession first prepareStage then preparationRoute;
        decide preparationRoute;
        if stageReview.reason != "" then done;
        if reviewCall.plan.edit->isEmpty() and stageReview.reason == "" then observeCommittedDraft;
        else edit;
        succession first edit then commitRoute;
        decide commitRoute;
        if edit.editResult.committed then commit;
        else reportEditFailure;
        succession first commit then recordCommit;
        succession first recordCommit then committed;
        succession first observeCommittedDraft then committed;
        merge committed;
        then registerAttempt;
        succession first registerAttempt then validate;
        succession first validate then validationRoute;
        decide validationRoute;
        if validate.checkResult.outcome == UC01Outcome::accepted then issueOffer;
        else reportValidationFailure;
        succession first issueOffer then approve;
        succession first approve then recordApprovalResult;
    }
}
