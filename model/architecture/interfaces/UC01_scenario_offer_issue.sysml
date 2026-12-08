package SysengUC01ScenarioOfferIssue {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::DraftAtStage;
    private import SysengUC01Stage::UC01StageReview;
    private import SysengUC01ScenarioAgreement::SameScenarioReviewer;
    private import SysengUC01ScenarioAgreement::UC01VerifiedEarlyScenario;
    private import SysengUC01ScenarioAgreementEvidence::*;
    private import SysengUC01ScenarioAgreementOwner::UC01ScenarioReviewOccurrence;
    private import SysengUC01ScenarioRecords::*;
    private import SysengUC01ScenarioReviewPayloads::*;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioProposal;

    calc def CaptureCheckedScenarioOffer {
        doc /* Derive issuance evidence from the actual checked Design Control
               offer and independent correlated ModelAdapter preflight. */
        in ref stage : UC01StageReview;
        in ref proposal : UC01EarlyScenarioProposal[0..1];
        in ref preflight : UC01VerifiedEarlyScenario[0..1];
        in attribute route : UC01ScenarioReviewRoute;
        in attribute designControlConnection : Boolean;
        in ref caller : AuthenticatedCaller;
        ref working : UC01Draft[0..1] =
            if stage.offered->notEmpty() ?
                DraftAtStage(stage.current.working, stage.offered.draft.revision.stageName) else ();
        ref scope : UC01ScenarioReviewScope[0..1] =
            if stage.offered->notEmpty() ? new UC01ScenarioReviewScope(reviewer = caller, offer = stage.offered) else ();
        return item checked : UC01CheckedScenarioOffer[0..1] =
            if IsProtectedScenarioReviewRoute(route, designControlConnection, caller) and
                stage.checkEvidence->notEmpty() and stage.checkEvidence.outcome == UC01Outcome::accepted and
                scope->notEmpty() and working->notEmpty() and working.draftId == scope.offer.draft.draftId and
                SameRevision(working.revision, scope.offer.draft.revision) and
                ScenarioPreflightMatches(caller, scope, proposal, preflight)
            ? new UC01CheckedScenarioOffer(scope = scope, validationSequence = stage.current.lastValidationSequence,
                proposal = proposal, verified = preflight) else ();
    }

    calc def CompareAndIssueScenarioOffer {
        doc /* The existing governed Records update creates an unagreed pending
               record only from independent owner issuance. First issue
               compares against absence. Replacement compares with the exact
               prior same-stage tombstone within the owner-ordered update
               and requires a strictly newer witnessed validation sequence. */
        in ref live : UC01ScenarioAgreementRecord[0..1];
        in ref change : UC01ScenarioAgreementChange;
        in ref observed : UC01CheckedScenarioOffer[0..1];
        in attribute route : UC01ScenarioReviewRoute;
        in attribute designControlConnection : Boolean;
        in ref caller : AuthenticatedCaller;
        return item pending : UC01ScenarioAgreementRecord[0..1] =
            if IsProtectedScenarioReviewRoute(route, designControlConnection, caller) and
                observed->notEmpty() and observed.validationSequence >= 0 and change.issueOffer->notEmpty() and
                change.acceptAgreement->isEmpty() and change.retireAgreement->isEmpty() and
                IsCurrentScenarioReview(observed.scope, change.issueOffer.offer, change.issueOffer.reviewer) and
                SameScenarioReviewer(observed.scope.reviewer, caller, caller.projectId) and
                ScenarioPreflightMatches(caller, observed.scope, observed.proposal, observed.verified) and
                (if live->isEmpty() ? change.expected->isEmpty() else
                    (change.expected->notEmpty() and live.retiredBy->notEmpty() and live.checkedOffer->notEmpty() and
                    IsCurrentScenarioReview(live.review, live.checkedOffer.scope.offer, live.checkedOffer.scope.reviewer) and
                    observed.validationSequence > live.checkedOffer.validationSequence and
                    IsCurrentScenarioReview(live.review, change.expected.offer, change.expected.reviewer) and
                    IsEngineerInScenarioProject(caller, live.review) and
                    live.review.offer.draft.revision.stageName == observed.scope.offer.draft.revision.stageName and
                    live.review.offer.offerId != observed.scope.offer.offerId))
            ? new UC01ScenarioAgreementRecord(review = observed.scope, checkedOffer = observed) else ();
    }

    calc def ReadIssuedScenarioOffer {
        doc /* The protected current offer supplies its stored verified scenario
               terms regardless of whether the engineer has agreed yet. */
        in ref caller : AuthenticatedCaller;
        in ref expected : UC01ScenarioReviewScope;
        in ref live : UC01ScenarioAgreementRecord[0..1];
        return ref offer : UC01CheckedScenarioOffer[0..1] =
            if live->notEmpty() and live.retiredBy->isEmpty() and live.checkedOffer->notEmpty() and
                IsCurrentScenarioReview(live.review, expected.offer, expected.reviewer) and
                IsCurrentScenarioReview(live.review, live.checkedOffer.scope.offer, caller)
            ? live.checkedOffer else ();
    }

    calc def ReadOwnerRetirementWitness {
        doc /* The gateway takes the independent retirement witness from the
               invalidated R4 owner occurrence, after the authorized result and
               before applying the associated ordered Records update. */
        in ref owner : UC01ScenarioReviewOccurrence;
        in attribute route : UC01ScenarioReviewRoute;
        in attribute designControlConnection : Boolean;
        in ref caller : AuthenticatedCaller;
        return ref witness : UC01ScenarioAgreementRetirement[0..1] =
            if IsProtectedScenarioReviewRoute(route, designControlConnection, caller) and
                owner.life.invalidated and owner.life.retirementWitness->notEmpty() and
                IsEngineerInScenarioProject(caller, owner.life.currentReview) and
                RetiresCurrentScenarioReview(owner.life.currentReview, owner.life.retirementWitness)
            ? owner.life.retirementWitness else ();
    }
}
