package SysengUC01GovernedDraftWrite {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01DraftEffectInterface::*;
    private import SysengUC01GovernedDraftCorrelation::*;
    private import SysengWorkflowDispatchInterface::*;
    private import SysengRecordsInterface::ProjectRecordUpdate;
    private import SysengUC01GovernedValidationRun::RegisterAndObserveDraftValidation;
    private import SysengUC01Review::ReviewCurrentStage;
    private import SysengUC01SettledDraftReview::*;
    private import SysengUC01Stage::*;

    action def RequestGovernedDraftCommit {
        doc /* The existing Gateway authorizes this effect separately from the reply.
               Re-read active authority at actual writer entry and compare version,
               predecessor, approved inputs, governing policy and scenario authority in
               the existing single Records transaction. Suppression does not enter the
               writer. Resolve only one settlement and retain unknown for reconciliation. */
        in item staged : StagedEffect;
        in item recordUpdate : ProjectRecordUpdate;
        out item receipt : StagedEffectReceipt[0..1];
    }

    action def ReadGovernedDraftCommit {
        doc /* Independently reconcile the exact committed version, source and current
               prepared attempt for this receipt. Preserve the ledger and reassessed work.
               Return no continuation if current readback cannot be established. */
        in item receipt : UC01DraftEffectReceipt;
        in item reviewCall : UC01ReviewCall;
        out item settled : UC01SettledDraftReview[0..1];
    }

    action def CommitGovernedDraft {
        doc /* Settle the fenced write and join incumbent review on fresh readback and checks. */
        in item reviewCall : UC01ReviewCall;
        in item prepared : UC01PreparedDraftEffect;
        out attribute outcome : UC01Outcome = UC01Outcome::unavailable;
        out attribute reason : String = "the draft commit requires authoritative reconciliation";
        out item stageReview : UC01StageReview[0..1];

        action readCommitted : ReadGovernedDraftCommit {
            in item :>> receipt = commit.receipt.draftUpdate;
            in item :>> reviewCall = reviewCall;
        }
        action registerAndObserve : RegisterAndObserveDraftValidation {
            in item :>> draftEffect = prepared;
            in item :>> settled = readCommitted.settled;
            in item :>> source = prepared.recordUpdate.workingDraftSourceCommit.source;
            in item :>> validationIdentity = prepared.staged.draftUpdate.validation;
        }
        action reviewCommitted : ReviewCurrentStage {
            in item :>> reviewCall = new UC01ReviewCall(
                plan = new UC01StageWorkPlan(candidate = reviewCall.plan.candidate, prior = reviewCall.plan.prior,
                    discussion = reviewCall.plan.discussion, edit = reviewCall.plan.edit,
                    validation = registerAndObserve.observed, reply = ()),
                current = reviewCall.current, order = reviewCall.order, expectedStage = reviewCall.expectedStage,
                reopened = reviewCall.reopened, correctionRequired = reviewCall.correctionRequired,
                capturedNeeds = reviewCall.capturedNeeds);
            in item :>> settledDraft = readCommitted.settled;
            in item :>> registeredDraft = registerAndObserve.registration;
        }

        first start;
        then action commit : RequestGovernedDraftCommit {
            in item :>> staged = prepared.staged;
            in item :>> recordUpdate = prepared.recordUpdate;
        }
        then decide commitRoute;
        if commit.receipt->notEmpty() and commit.receipt.effectId == prepared.staged.effectId and
            commit.receipt.outcome == "independent denial" and commit.receipt.draftUpdate->isEmpty() then reportDenial;
        if commit.receipt->notEmpty() and commit.receipt.effectId == prepared.staged.effectId and
            (commit.receipt.outcome == "stale pass" and commit.receipt.draftUpdate->isEmpty() or
               MatchesDraftWriteDisposition(prepared, commit.receipt, UC01DraftWriteDisposition::noAttempt)) then reportSuppression;
        if commit.receipt->notEmpty() and MatchesDraftWriteDisposition(prepared, commit.receipt,
            UC01DraftWriteDisposition::failed) then reportWriteFailure;
        if commit.receipt->notEmpty() and MatchesCommittedDraftReceipt(prepared, commit.receipt) then readCommitted;
        else done;
        action reportDenial {
            assign outcome := UC01Outcome::rejected;
            assign reason := "the current independent rule denies writer entry";
        } then done;
        action reportSuppression {
            assign outcome := UC01Outcome::blocked;
            assign reason := "the governed writer entry was suppressed";
        } then done;
        action reportWriteFailure {
            assign outcome := UC01Outcome::failed;
            assign reason := "the governed draft write failed";
        } then done;
        succession first readCommitted then readBackRoute;
        decide readBackRoute;
        if readCommitted.settled->notEmpty() and
            readCommitted.settled.designVersion == commit.receipt.draftUpdate.committedDesignVersion and
            SameRevision(readCommitted.settled.candidate.revision, prepared.staged.draftUpdate.successor) and
            MatchesPreparedCommit(readCommitted.settled, reviewCall) then registerAndObserve;
        else reportReadbackUnavailable;
        action reportReadbackUnavailable {
            assign reason := "the committed draft readback or prepared attempt is unavailable";
        } then done;
        succession first registerAndObserve then validationObservationRoute;
        decide validationObservationRoute;
        if registerAndObserve.observed->notEmpty() and
            registerAndObserve.observed.attemptId == prepared.staged.draftUpdate.validation.attemptId and
            registerAndObserve.observed.sequence == prepared.staged.draftUpdate.validation.sequence and
            SameRevision(registerAndObserve.observed.checked, readCommitted.settled.candidate.revision) then reviewCommitted;
        else reportReadbackUnavailable;
        succession first reviewCommitted then retainReview;
        action retainReview {
            assign stageReview := reviewCommitted.stageReview;
            assign outcome := reviewCommitted.stageReview.outcome;
            assign reason := reviewCommitted.stageReview.reason;
        } then done;
    }
}
