package SysengUC01ScenarioAgreementRetirement {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import ControlFunctions::exists;
    private import SysengUC01Drafts::*;
    private import SysengUC01Feedback::UC01FeedbackResolution;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01Ledger::DraftAtStage;
    private import SysengUC01ScenarioAgreementEvidence::*;

    action def ProjectScenarioReopening {
        doc /* Observe the approved workflow's positive reopening response for
               this scope. A proposed or refused reopening supplies no notice. */
        in item scope : UC01ScenarioReviewScope;
        in item decision : UC01FeedbackResolution;
        out item notice : UC01ScenarioAgreementRetirement[0..1] = ();

        first start;
        then action observeReopening {
            assign notice := ();
            if decision.outcome == UC01Outcome::retry and decision.earlierApproval->notEmpty() and
                IsCurrentScenarioReview(scope, decision.earlierApproval.reviewedOffer, scope.reviewer) {
                assign notice := new UC01ScenarioAgreementRetirement(
                    previous = scope, cause = UC01ScenarioRetirementCause::reopened);
            }
        }
        then done;
    }

    action def ProjectScenarioSupersession {
        doc /* Observe ReassessDependentDrafts after the authorized commit. Retire
               an agreement for the replaced working draft or an affected
               dependent draft whose exact prerequisites require revalidation. */
        in item scope : UC01ScenarioReviewScope;
        in item previousLedger : UC01ReviewLedger;
        in item updatedLedger : UC01ReviewLedger;
        in attribute affectedStages : String[0..*] ordered;
        out item notice : UC01ScenarioAgreementRetirement[0..1] = ();

        first start;
        then action observeSupersession {
            assign notice := ();
            if updatedLedger.committedKeys->size() > previousLedger.committedKeys->size() and
                DraftAtStage(previousLedger.working, scope.offer.draft.revision.stageName)->exists {
                in previous : UC01Draft;
                previous.draftId == scope.offer.draft.draftId and
                    SameRevision(previous.revision, scope.offer.draft.revision)
            } and (affectedStages->includes(scope.offer.draft.revision.stageName) or
                DraftAtStage(updatedLedger.working, scope.offer.draft.revision.stageName)->exists {
                    in successor : UC01Draft;
                    not SameRevision(successor.revision, scope.offer.draft.revision)
                }) {
                assign notice := new UC01ScenarioAgreementRetirement(
                    previous = scope, cause = UC01ScenarioRetirementCause::superseded);
            }
        }
        then done;
    }

    dependency reopeningResult from ProjectScenarioReopening
        to SysengUC01Feedback::RespondToWithheldApproval::feedbackResult;
    dependency committedReassessment from ProjectScenarioSupersession
        to SysengUC01Reassessment::ReassessDependentDrafts::updatedLedger,
           SysengUC01Reassessment::ReassessDependentDrafts::affectedStages;
}
