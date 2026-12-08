package SysengUC01ScenarioReviewPayloads {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;
    private import SysengDesignTypes::SimulationRequest;
    private import SysengUC01Drafts::*;
    private import SysengUC01Checks::CheckedInputsMatch;
    private import SysengUC01ScenarioAgreement::*;
    private import SysengUC01ScenarioAgreementEvidence::UC01ScenarioReviewScope;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioProposal;

    enum def UC01ScenarioReviewRoute {
        doc /* The observed gateway route. It never comes from a request
               payload or a claimed caller field. */
        enum protectedReview;
        enum sharedModelRequest;
        enum genericForwarding;
    }

    calc def IsProtectedScenarioReviewRoute {
        doc /* Only the authenticated Design Control review route can
               prepare and issue a pre-assembly scenario offer. */
        in attribute route : UC01ScenarioReviewRoute;
        in attribute designControlConnection : Boolean;
        in ref caller : AuthenticatedCaller;
        return attribute allowed : Boolean = route == UC01ScenarioReviewRoute::protectedReview and
            designControlConnection and caller.role == CallerRole::engineer and
            HasText(caller.principalId) and HasText(caller.projectId);
    }

    item def UC01ProtectedScenarioTerms {
        doc /* The exact pre-assembly terms presented on the protected review.
               Project and reviewer are bound independently by the broker. */
        item revision : UC01RevisionBinding;
        item scenario : SimulationRequest;
        attribute baseSnapshotId : String;
        attribute modelEntry : String;
        attribute overlaySnapshotId : String;
        attribute closureFingerprint : String;
        attribute boundInputs : String;
        attribute expectedBehaviour : String;
    }

    item def UC01ProtectedScenarioDecision {
        doc /* An explicit optional decision echoing the exact presented terms. */
        attribute agreed : Boolean;
        item reviewedTerms : UC01ProtectedScenarioTerms;
    }

    calc def ScenarioPreflightMatches {
        doc /* Accept only independent provider evidence for the exact protected
               reviewer, current draft, validated inputs and displayed terms. */
        in ref caller : AuthenticatedCaller;
        in ref scope : UC01ScenarioReviewScope;
        in ref proposed : UC01EarlyScenarioProposal[0..1];
        in ref verified : UC01VerifiedEarlyScenario[0..1];
        return attribute matches : Boolean =
            proposed->notEmpty() and verified->notEmpty() and
            HasText(scope.offer.offerId) and DraftIsIdentified(scope.offer.draft) and
            SameScenarioReviewer(scope.reviewer, caller, proposed.terms.base.scope.projectId) and
            SameScenarioReviewer(scope.reviewer, proposed.reviewer, caller.projectId) and
            SameRevision(scope.offer.draft.revision, verified.revision) and
            CheckedInputsMatch(scope.offer.draft.inputs, verified.checkedInputs, 1) and
            SameScenarioTerms(proposed.terms, verified.terms);
    }

    calc def PresentProtectedScenario {
        doc /* The protected read returns this presentation only for a
               current verified scenario in the authenticated review scope. */
        in ref caller : AuthenticatedCaller;
        in ref scope : UC01ScenarioReviewScope;
        in ref proposed : UC01EarlyScenarioProposal[0..1];
        in ref verified : UC01VerifiedEarlyScenario[0..1];
        return item displayed : UC01ProtectedScenarioTerms[0..1] =
            if ScenarioPreflightMatches(caller, scope, proposed, verified) ?
                new UC01ProtectedScenarioTerms(revision = verified.revision, scenario = verified.terms.request,
                    baseSnapshotId = verified.terms.base.scope.snapshotId,
                    modelEntry = verified.terms.base.modelEntry,
                    overlaySnapshotId = verified.terms.overlaySnapshotId,
                    closureFingerprint = verified.terms.closureFingerprint,
                    boundInputs = verified.terms.boundInputs,
                    expectedBehaviour = verified.terms.expectedBehaviour)
            else ();
    }

    calc def EchoesProtectedScenario {
        doc /* A positive decision must echo the qualified scenario, source
               identity, inputs and independent expected behaviour exactly. */
        in ref response : UC01ProtectedScenarioDecision[0..1];
        in ref exact : UC01VerifiedEarlyScenario;
        return attribute matches : Boolean = response->notEmpty() and response.agreed == true and
            SameRevision(response.reviewedTerms.revision, exact.revision) and
            response.reviewedTerms.scenario.scenarioName == exact.terms.request.scenarioName and
            response.reviewedTerms.baseSnapshotId == exact.terms.base.scope.snapshotId and
            response.reviewedTerms.modelEntry == exact.terms.base.modelEntry and
            response.reviewedTerms.overlaySnapshotId == exact.terms.overlaySnapshotId and
            response.reviewedTerms.closureFingerprint == exact.terms.closureFingerprint and
            response.reviewedTerms.boundInputs == exact.terms.boundInputs and
            response.reviewedTerms.expectedBehaviour == exact.terms.expectedBehaviour;
    }
}
