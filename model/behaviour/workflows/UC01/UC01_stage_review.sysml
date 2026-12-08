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
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioProposal;
    private import SysengUC01ScenarioAgreement::UC01EarlyScenarioReview;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;

    action def ReviewCurrentStage {
        doc /* Orders draft work, authorized commit, invalidation, validation and approval. */
        in item reviewCall : UC01ReviewCall;
        in item earlyScenarioReview : UC01EarlyScenarioReview[0..1] default = ();
        out item offeredScenario : UC01EarlyScenarioProposal[0..1] = ();
        out item scenarioAgreement : UC01AcceptedEarlyScenario[0..1] = ();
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
            in item :>> presentedScenario = offeredScenario;
            in item :>> scenarioReview = earlyScenarioReview;
        }
        action prepareStage {
            assign offeredScenario := ();
            assign scenarioAgreement := ();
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
            if earlyScenarioReview->notEmpty() {
                assign offeredScenario := earlyScenarioReview.proposal;
            }
        }
        action recordApprovalResult {
            assign scenarioAgreement := approve.scenarioAgreement;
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
