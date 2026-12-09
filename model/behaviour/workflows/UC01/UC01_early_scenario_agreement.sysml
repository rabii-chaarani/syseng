package SysengUC01ScenarioAgreement {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;
    private import SysengUC01Drafts::*;
    private import SysengUC01Checks::CheckedInputsMatch;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioTerms;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioProposal;

    item def UC01EarlyScenarioConfirmation {
        doc /* The separate explicit scenario response received with the ordinary
               vote. The protected channel supplies the caller and project. */
        item caller : AuthenticatedCaller;
        attribute explicitlyAgreed : Boolean[0..1] default = ();
        attribute offerId : String;
        attribute draftId : String;
        item revision : UC01RevisionBinding;
        item terms : UC01EarlyScenarioTerms;
    }

    item def UC01VerifiedEarlyScenario {
        doc /* An independent preflight returns this only after verifying the immutable
               base, materializing the exact revision's immutable overlay and verifying
               their complete executable dependency closure. Resolve one canonical
               qualified scenario in that closure, validate its bound inputs and
               bind the separately specified expectation to those terms. */
        item revision : UC01RevisionBinding;
        item terms : UC01EarlyScenarioTerms;
        item checkedInputs : UC01RevisionBinding[0..*] ordered;
    }

    item def UC01EarlyScenarioReview {
        doc /* Correlated channel and preflight evidence for the current review. */
        item proposal : UC01EarlyScenarioProposal[0..1] default = ();
        item confirmation : UC01EarlyScenarioConfirmation[0..1] default = ();
        item verified : UC01VerifiedEarlyScenario[0..1] default = ();
    }

    item def UC01AcceptedEarlyScenario {
        doc /* Exact agreement evidence for Design Control to retain. The terms
               record a reviewed scenario, inputs and independent expectations
               without conveying execution intent or admission. */
        item reviewedOffer : UC01ApprovalOffer;
        item reviewedScenario : UC01EarlyScenarioProposal;
        item verified : UC01VerifiedEarlyScenario;
    }

    calc def SameScenarioReviewer {
        doc /* Bind the protected responder to the engineer and project presented by
               Design Control. The accepted model base belongs to that same project. */
        in ref offeredTo : AuthenticatedCaller;
        in ref repliedBy : AuthenticatedCaller;
        in attribute project : String;
        return attribute matches : Boolean =
            offeredTo.role == CallerRole::engineer and repliedBy.role == CallerRole::engineer and
            HasText(offeredTo.principalId) and HasText(project) and
            offeredTo.principalId == repliedBy.principalId and
            offeredTo.projectId == project and repliedBy.projectId == project;
    }

    calc def SameScenarioTerms {
        doc /* Compare all executable and expected facts. Equal omitted values
               provide no positive evidence. */
        in ref offered : UC01EarlyScenarioTerms;
        in ref observed : UC01EarlyScenarioTerms;
        return attribute matches : Boolean =
            HasText(offered.base.scope.snapshotId) and HasText(offered.base.modelEntry) and
            HasText(offered.overlaySnapshotId) and HasText(offered.closureFingerprint) and
            HasText(offered.request.scenarioName) and HasText(offered.boundInputs) and
            HasText(offered.expectedBehaviour) and
            offered.base.scope.projectId == observed.base.scope.projectId and
            offered.base.scope.snapshotId == observed.base.scope.snapshotId and
            offered.base.modelEntry == observed.base.modelEntry and
            offered.overlaySnapshotId == observed.overlaySnapshotId and
            offered.closureFingerprint == observed.closureFingerprint and
            offered.request.scenarioName == observed.request.scenarioName and
            offered.boundInputs == observed.boundInputs and
            offered.expectedBehaviour == observed.expectedBehaviour;
    }

    action def CaptureEarlyScenarioAgreement {
        doc /* After the ordinary reply has matched the protected current-draft
               review, capture its optional independent agreement. Absent,
               inconsistent or stale evidence leaves the vote's result intact. */
        in item offer : UC01ApprovalOffer;
        in item proposal : UC01EarlyScenarioProposal[0..1];
        in item evidence : UC01EarlyScenarioReview[0..1] default = ();
        out item agreement : UC01AcceptedEarlyScenario[0..1] = ();

        first start;
        then action clearAgreement { assign agreement := (); }
        then decide agreementRoute;
        if HasText(offer.offerId) and DraftIsIdentified(offer.draft) and offer.draft.inputsObserved and
            proposal->notEmpty() and evidence.confirmation->notEmpty() and
            evidence.verified->notEmpty() and evidence.confirmation.explicitlyAgreed == true and
            evidence.confirmation.offerId == offer.offerId and
            evidence.confirmation.draftId == offer.draft.draftId and
            SameRevision(offer.draft.revision, evidence.confirmation.revision) and
            SameRevision(offer.draft.revision, evidence.verified.revision) and
            SameScenarioReviewer(proposal.reviewer, evidence.confirmation.caller,
                proposal.terms.base.scope.projectId) and
            SameScenarioTerms(proposal.terms, evidence.confirmation.terms) and
            SameScenarioTerms(proposal.terms, evidence.verified.terms) and
            CheckedInputsMatch(offer.draft.inputs, evidence.verified.checkedInputs, 1) then recordAgreement;
        else done;

        action recordAgreement {
            assign agreement := new UC01AcceptedEarlyScenario(
                reviewedOffer = offer, reviewedScenario = proposal, verified = evidence.verified);
        } then done;
    }
}
