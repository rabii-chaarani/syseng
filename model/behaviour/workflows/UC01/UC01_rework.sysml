package SysengUC01Feedback {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::*;
    private import SysengUC01Stage::UC01StageReview;

    enum def UC01FeedbackKind {
        doc /* Classifies feedback on the actual withheld offer. */
        clearCorrection;
        unresolvedDecision;
        affectsEarlierApproval;
    }

    item def UC01ReopenReply {
        doc /* The engineer's decision to revisit one current earlier approval. */
        attribute responder : UC01Actor;
        attribute withheldOfferId : String;
        attribute earlierOfferId : String;
        attribute reopen : Boolean default = false;
    }

    item def UC01ReviewFeedback {
        doc /* Feedback identifying the offer and, where relevant, an earlier approval. */
        attribute offerId : String;
        attribute kind : UC01FeedbackKind;
        attribute earlierOfferId : String default = "";
        item reopening : UC01ReopenReply[0..1] default = ();
    }

    item def UC01FeedbackResolution {
        doc /* Required next work and the earlier approval identified to the engineer. */
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item earlierApproval : UC01ApprovedDraft[0..1];
    }

    action def RespondToWithheldApproval {
        doc /* Routes a current withholding to correction, a question, or an engineer's reopening decision. */
        in item withheldReview : UC01StageReview;
        in item feedback : UC01ReviewFeedback[0..1] default = ();
        in attribute order : String[*] ordered;
        out item feedbackResult : UC01FeedbackResolution;

        first start;
        then action acceptCurrentFeedback {
            assign feedbackResult := new UC01FeedbackResolution(
                outcome = UC01Outcome::question, reason = "awaiting feedback on the withheld offer",
                earlierApproval = ());
        }
        then decide feedbackRoute;
        if withheldReview.withheld and not withheldReview.offered->isEmpty() and
           not feedback->isEmpty() and feedback.offerId == withheldReview.offered.offerId then responseRoute;
        else awaitFeedback;

        decide responseRoute;
        if feedback.kind == UC01FeedbackKind::clearCorrection then requestCorrection;
        if feedback.kind == UC01FeedbackKind::unresolvedDecision then askFocusedQuestion;
        if feedback.kind == UC01FeedbackKind::affectsEarlierApproval then identifyEarlierApproval;
        else awaitFeedback;

        action askFocusedQuestion {
            assign feedbackResult.reason := "ask a focused question about the unresolved decision";
        } then done;
        action requestCorrection {
            assign feedbackResult.outcome := UC01Outcome::retry;
            assign feedbackResult.reason := "revise and resubmit the withheld draft";
        } then done;
        action identifyEarlierApproval {
            assign feedbackResult.earlierApproval := ApprovedOffer(withheldReview.current.approved,
                feedback.earlierOfferId);
            if feedbackResult.earlierApproval->isEmpty() or not EarlierStage(order,
                feedbackResult.earlierApproval.reviewedOffer.draft.revision.stageName,
                withheldReview.offered.draft.revision.stageName, 1) {
                assign feedbackResult.earlierApproval := ();
                assign feedbackResult.reason := "identify a current earlier approval before reopening it";
            } else {
                assign feedbackResult.reason := "the engineer must decide whether to reopen the identified approval";
                if not feedback.reopening->isEmpty() and feedback.reopening.responder == UC01Actor::engineer and
                   feedback.reopening.withheldOfferId == withheldReview.offered.offerId and
                   feedback.reopening.earlierOfferId == feedbackResult.earlierApproval.reviewedOffer.offerId {
                    if feedback.reopening.reopen {
                        assign feedbackResult.outcome := UC01Outcome::retry;
                        assign feedbackResult.reason := "revise the reopened draft before reapproving its dependents";
                    } else {
                        assign feedbackResult.reason := "the engineer kept the earlier approval";
                    }
                }
            }
        } then done;
        action awaitFeedback; then done;
    }
}

package SysengUC01ReviewSequence {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Capture::UC01CapturedNeeds;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01Stage::*;
    private import SysengUC01Review::ReviewCurrentStage;
    private import SysengUC01Feedback::*;

    item def UC01WorkStep {
        doc /* One supplied stage attempt and any feedback on its offer. */
        item plan : UC01StageWorkPlan;
        item feedback : UC01ReviewFeedback[0..1] default = ();
    }

    item def UC01SequenceResult {
        doc /* Current approval evidence, pending stages, and the most recent boundary responses. */
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item ledger : UC01ReviewLedger;
        attribute pending : String[0..*] ordered;
        item lastReview : UC01StageReview[0..1];
        item feedback : UC01FeedbackResolution[0..1];
    }

    private calc def PendingAfterReview {
        doc /* Preserves selected order while adding newly affected work. */
        in attribute order : String[*] ordered;
        in attribute prevPending : String[*];
        in attribute affected : String[*];
        in attribute acceptedStage : String;
        return attribute pendingStages : String[*] ordered = order->select {
            in stage : String;
            (prevPending->includes(stage) or affected->includes(stage)) and stage != acceptedStage
        };
    }

    action def ReviewStageSequence {
        doc /* Runs stage plans in order and inserts correction and reassessment work when authorized. */
        in attribute stages : String[1..*] ordered;
        in item transcript : UC01WorkStep[0..*] ordered default = ();
        in item captured : UC01CapturedNeeds;
        out item sequenceResult : UC01SequenceResult;
        attribute position : Integer = 1;
        attribute correctionRequired : Boolean = false;
        out item reopenTarget : UC01ApprovedDraft[0..1] = ();

        action reviewStage : ReviewCurrentStage {
            in item :>> reviewCall = new UC01ReviewCall(
                plan = transcript#(position).plan, current = sequenceResult.ledger,
                order = stages, expectedStage = sequenceResult.pending#(1),
                reopened = reopenTarget, correctionRequired = correctionRequired,
                capturedNeeds = captured);
        }
        action respond : RespondToWithheldApproval {
            in item :>> withheldReview = sequenceResult.lastReview;
            in item :>> feedback = transcript#(position).feedback;
            in attribute :>> order = stages;
        }
        action startReviews {
            assign position := 1;
            assign correctionRequired := false;
            assign reopenTarget := ();
            assign sequenceResult := new UC01SequenceResult(outcome = UC01Outcome::blocked,
                reason = "", ledger = new UC01ReviewLedger(working = (), approved = (), revalidate = (),
                    committedKeys = (), attemptIds = (), lastValidationSequence = -1),
                pending = stages, lastReview = (), feedback = ());
        }
        action recordReview {
            assign sequenceResult.lastReview := reviewStage.stageReview;
            assign sequenceResult.ledger := reviewStage.stageReview.current;
            assign sequenceResult.outcome := reviewStage.stageReview.outcome;
            assign sequenceResult.reason := reviewStage.stageReview.reason;
            if reviewStage.stageReview.editEvidence->exists { in edit : SysengUC01Edit::UC01EditResult; edit.committed } {
                assign reopenTarget := ();
                assign correctionRequired := false;
            }
            assign sequenceResult.pending := PendingAfterReview(stages, sequenceResult.pending,
                reviewStage.stageReview.affectedStages, if sequenceResult.outcome == UC01Outcome::accepted ?
                    transcript#(position).plan.candidate.revision.stageName else "");
        }
        action advanceTranscript {
            assign position := position + 1;
        }
        action recordFeedback {
            assign sequenceResult.feedback := respond.feedbackResult;
            assign sequenceResult.outcome := respond.feedbackResult.outcome;
            assign sequenceResult.reason := respond.feedbackResult.reason;
            if respond.feedbackResult.outcome == UC01Outcome::retry {
                assign correctionRequired := true;
                assign reopenTarget := respond.feedbackResult.earlierApproval;
                if not reopenTarget->isEmpty() {
                    assign sequenceResult.pending := (reopenTarget.reviewedOffer.draft.revision.stageName,
                        sequenceResult.pending);
                }
            }
        }
        action awaitNextStage {
            assign sequenceResult.outcome := if correctionRequired ? UC01Outcome::retry else UC01Outcome::question;
            if sequenceResult.reason == "" {
                assign sequenceResult.reason := "the next selected stage is awaiting its inputs";
            }
        } then done;
        action finishReviews {
            assign sequenceResult.outcome := if position > transcript->size() ? UC01Outcome::accepted else UC01Outcome::blocked;
            assign sequenceResult.reason := if position > transcript->size() ? "" else
                "unconsumed plans remain outside the selected stage sequence";
        } then done;

        first start;
        then startReviews;
        succession first startReviews then nextWork;
        merge nextWork;
        then decide pendingRoute;
        if sequenceResult.pending->isEmpty() then finishReviews;
        if not sequenceResult.pending->isEmpty() and position > transcript->size() then awaitNextStage;
        else reviewStage;
        succession first reviewStage then recordReview;
        succession first recordReview then resultRoute;
        decide resultRoute;
        if sequenceResult.outcome == UC01Outcome::accepted then nextAttempt;
        if sequenceResult.outcome != UC01Outcome::accepted and sequenceResult.lastReview.withheld then respond;
        else done;
        succession first respond then recordFeedback;
        succession first recordFeedback then recoveryRoute;
        decide recoveryRoute;
        if sequenceResult.outcome == UC01Outcome::retry then nextAttempt;
        else done;
        merge nextAttempt;
        then advanceTranscript;
        succession first advanceTranscript then nextWork;
    }
}
