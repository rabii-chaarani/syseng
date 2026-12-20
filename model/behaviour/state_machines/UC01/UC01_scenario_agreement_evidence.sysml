package SysengUC01ScenarioAgreementEvidence {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::notEmpty;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengUC01Drafts::*;
    private import SysengUC01Checks::CheckedInputsMatch;
    private import SysengUC01ScenarioAgreement::*;

    item def UC01ScenarioReviewScope {
        doc /* The authenticated project, engineer and exact current offer from
               Design Control. The scope is fixed for this offer's lifecycle. */
        item reviewer : AuthenticatedCaller;
        item offer : UC01ApprovalOffer;
    }

    enum def UC01ScenarioRetirementCause {
        doc /* Changes to the current draft that invalidate its agreement. */
        enum reopened;
        enum superseded;
    }

    item def UC01ScenarioAgreementRetirement {
        doc /* Design Control's notification of an authorized reopening or committed
               supersession, naming the affected old scope. On supersession,
               affected scopes include those whose exact prerequisite revisions
               require revalidation. Denial, a proposed change and a correction
               that has yet to commit supply no supersession. */
        item previous : UC01ScenarioReviewScope;
        attribute cause : UC01ScenarioRetirementCause;
    }

    enum def UC01ScenarioAgreementOutcome {
        doc /* The internal result of processing an agreement or retirement event. */
        enum recorded;
        enum duplicate;
        enum unavailable;
        enum retired;
    }

    calc def IsCurrentScenarioReview {
        doc /* Match an identified draft and exact offer against this project's
               authenticated engineer and current approved review scope. */
        in ref current : UC01ScenarioReviewScope;
        in ref offer : UC01ApprovalOffer;
        in ref reviewer : AuthenticatedCaller;
        return attribute matches : Boolean = HasText(current.offer.offerId) and
            DraftIsIdentified(current.offer.draft) and
            SameScenarioReviewer(current.reviewer, reviewer, current.reviewer.projectId) and
            current.offer.offerId == offer.offerId and current.offer.draft.draftId == offer.draft.draftId and
            SameRevision(current.offer.draft.revision, offer.draft.revision);
    }

    calc def IsCurrentScenarioAgreement {
        doc /* Correlate the agreement returned by the protected review to the
               offer Design Control still has open for this authenticated project. */
        in ref current : UC01ScenarioReviewScope;
        in ref observed : UC01AcceptedEarlyScenario;
        return attribute matches : Boolean =
            IsCurrentScenarioReview(current, observed.reviewedOffer, observed.reviewedScenario.reviewer) and
            observed.verified.terms.base.scope.projectId == current.reviewer.projectId and
            SameScenarioTerms(observed.reviewedScenario.terms, observed.verified.terms) and
            SameRevision(current.offer.draft.revision, observed.verified.revision) and
            CheckedInputsMatch(current.offer.draft.inputs, observed.verified.checkedInputs, 1);
    }

    calc def IsRepeatedScenarioAgreement {
        doc /* An exact replay has the same authorized scope and verified terms. */
        in ref current : UC01ScenarioReviewScope;
        in ref accepted : UC01AcceptedEarlyScenario;
        in ref observed : UC01AcceptedEarlyScenario;
        return attribute matches : Boolean = IsCurrentScenarioAgreement(current, observed) and
            SameScenarioTerms(accepted.verified.terms, observed.verified.terms);
    }

    calc def MatchesCurrentScenarioAgreement {
        doc /* A fresh offer cannot validate authority selected under a retired
               offer, even if its executable terms are unchanged. */
        in ref current : UC01ScenarioReviewScope;
        in ref prior : UC01AcceptedEarlyScenario;
        in ref live : UC01AcceptedEarlyScenario;
        return attribute matches : Boolean = IsCurrentScenarioAgreement(current, prior) and
            IsRepeatedScenarioAgreement(current, prior, live);
    }

    calc def RetiresCurrentScenarioReview {
        doc /* Only an actual reopening or supersession in this exact scope can
               retire its agreement. */
        in ref current : UC01ScenarioReviewScope;
        in ref notice : UC01ScenarioAgreementRetirement;
        return attribute matches : Boolean =
            (notice.cause == UC01ScenarioRetirementCause::reopened or
                notice.cause == UC01ScenarioRetirementCause::superseded) and
            IsCurrentScenarioReview(current, notice.previous.offer, notice.previous.reviewer);
    }

    calc def MatchesRetirementWitness {
        doc /* A notice retires only the exact scope that the owner has
               independently invalidated on an authorized result. */
        in ref current : UC01ScenarioReviewScope;
        in ref witness : UC01ScenarioAgreementRetirement[0..1];
        in ref notice : UC01ScenarioAgreementRetirement;
        return attribute matches : Boolean = witness->notEmpty() and
            witness.cause == notice.cause and RetiresCurrentScenarioReview(current, witness) and
            RetiresCurrentScenarioReview(current, notice);
    }
}
