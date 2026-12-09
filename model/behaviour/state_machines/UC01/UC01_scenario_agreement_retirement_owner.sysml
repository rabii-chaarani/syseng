package SysengUC01ScenarioRetirementOwner {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC01Feedback::UC01FeedbackResolution;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01ScenarioAgreementEvidence::*;
    private import SysengUC01ScenarioAgreementOwner::UC01ScenarioReviewOccurrence;
    private import SysengUC01ScenarioAgreementRetirement::*;

    private action def InvalidateWitnessedAuthority {
        doc /* Apply an owner-projected retirement before any further selection
               or admission can observe this historical agreement. */
        in ref part reviewOwner : UC01ScenarioReviewOccurrence;
        in item retirement : UC01ScenarioAgreementRetirement[0..1];

        first start;
        then action invalidateAuthority {
            if not reviewOwner.life.invalidated and retirement->notEmpty() and
                RetiresCurrentScenarioReview(reviewOwner.life.currentReview, retirement) {
                assign reviewOwner.life.invalidated := true;
                assign reviewOwner.life.reviewWitness := ();
                assign reviewOwner.life.retirementWitness := retirement;
            }
        }
        then done;
    }

    action def ApplyAuthorizedScenarioReopening {
        doc /* Consume the decision returned by Design Control's approved
               withholding workflow in the same owner-ordered operation. */
        in ref part ownerReview : UC01ScenarioReviewOccurrence;
        in item feedbackResult : UC01FeedbackResolution;

        first start;
        then action project : ProjectScenarioReopening {
            in item :>> scope = ownerReview.life.currentReview;
            in item :>> decision = feedbackResult;
        }
        then action invalidate : InvalidateWitnessedAuthority {
            in ref part :>> reviewOwner = ownerReview;
            in item :>> retirement = project.notice;
        }
        then done;
    }

    action def ApplyCommittedScenarioSupersession {
        doc /* Consume Design Control's committed reassessment result for this
               owner scope before making the new review current. */
        in ref part ownerReview : UC01ScenarioReviewOccurrence;
        in item beforeCommit : UC01ReviewLedger;
        in item afterCommit : UC01ReviewLedger;
        in attribute reassessedStages : String[0..*] ordered;

        first start;
        then action project : ProjectScenarioSupersession {
            in item :>> scope = ownerReview.life.currentReview;
            in item :>> previousLedger = beforeCommit;
            in item :>> updatedLedger = afterCommit;
            in attribute :>> affectedStages = reassessedStages;
        }
        then action invalidate : InvalidateWitnessedAuthority {
            in ref part :>> reviewOwner = ownerReview;
            in item :>> retirement = project.notice;
        }
        then done;
    }

    action def DispatchWitnessedScenarioRetirement {
        doc /* The owner can deliver its witnessed notice after invalidation.
               Delivery only retires the historical occurrence; it supplies
               no new authority or executable effect. */
        in ref part ownerReview : UC01ScenarioReviewOccurrence;

        first start;
        then decide deliveryRoute;
        if ownerReview.life.retirementWitness->notEmpty() then deliverNotice;
        else done;
        action deliverNotice {
            first start;
            then send ownerReview.life.retirementWitness to ownerReview;
            then done;
        } then done;
    }

    dependency orderedReopening from ApplyAuthorizedScenarioReopening
        to SysengUC01Feedback::RespondToWithheldApproval::feedbackResult;
    dependency orderedSupersession from ApplyCommittedScenarioSupersession
        to SysengUC01Reassessment::ReassessDependentDrafts::updatedLedger;
}
