package SysengUC01ScenarioClosure {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengWorkflowContracts::EvidenceScope;
    private import SysengUC01Drafts::*;
    private import SysengUC01Checks::CheckedInputsMatch;
    private import SysengUC01ScenarioAgreement::*;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioTerms;

    item def UC01ScenarioClosureRequest {
        doc /* Optional preflight on the protected draft's existing validation
               exchange. The gateway supplies this exact candidate and source
               selection. The expectation is independent of a run. */
        item offer : UC01ApprovalOffer;
        item proposed : UC01EarlyScenarioTerms;
    }

    item def UC01ScenarioClosureReceipt {
        doc /* Exact ModelAdapter preflight. Verify consumed base and overlay
               identities, canonical entry, all executable and imported
               dependencies, and the unique qualified scenario and bound inputs
               against the candidate revision. Report absence if incomplete. */
        attribute offerId : String;
        attribute draftId : String;
        item verified : UC01VerifiedEarlyScenario;
    }

    calc def BindVerifiedScenarioClosure {
        doc /* The gateway applies this to the corresponding validate call and
               actual ModelAdapter receipt on the outstanding provider exchange.
               No caller-supplied closure earns verification. */
        in ref request : UC01ScenarioClosureRequest;
        in ref expectedExchange : EvidenceExchange;
        in ref actualExchange : EvidenceExchange[0..1];
        in ref observedBase : EvidenceScope;
        in ref receipt : UC01ScenarioClosureReceipt[0..1];
        return ref verified : UC01VerifiedEarlyScenario[0..1] =
            if actualExchange->notEmpty() and receipt->notEmpty() and
                HasText(expectedExchange.invocationId) and HasText(expectedExchange.requestId) and
                expectedExchange.invocationId == actualExchange.invocationId and
                expectedExchange.requestId == actualExchange.requestId and
                HasText(request.offer.offerId) and DraftIsIdentified(request.offer.draft) and
                request.offer.offerId == receipt.offerId and request.offer.draft.draftId == receipt.draftId and
                HasText(observedBase.projectId) and observedBase.projectId == request.proposed.base.scope.projectId and
                observedBase.snapshotId == request.proposed.base.scope.snapshotId and
                SameRevision(request.offer.draft.revision, receipt.verified.revision) and
                CheckedInputsMatch(request.offer.draft.inputs, receipt.verified.checkedInputs, 1) and
                SameScenarioTerms(request.proposed, receipt.verified.terms)
            ? receipt.verified else ();
    }
}
