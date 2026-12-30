package SysengUC01StandaloneAgreement {
    doc /* After the ordinary approvals, Design Control reads the immutable
           assembly, identifies outstanding selections and presents checked
           terms to the authenticated engineer. Reconcile an unknown write
           before presenting another decision. Compare terms again at commit.
           Pass only the fully agreed selection to final validation. */
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::DistinctText;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;

    item def ScenarioTerms {
        doc /* A selected simulation of an exact standalone assembly. The
               inputs and expected behaviour are independently specified.
               The receipt binds the executable dependencies as well. */
        attribute designId : String;
        item assembly : UC01RevisionBinding;
        attribute scenarioId : String;
        attribute inputs : String;
        attribute expectedBehaviour : String;
        attribute closureFingerprint : String;
    }

    item def Agreement {
        doc /* Immutable receipt recorded only by the protected reviewer. */
        item reviewer : AuthenticatedCaller;
        attribute reviewId : String;
        item terms : ScenarioTerms;
    }

    calc def MatchesSelection {
        doc /* Compare all presented terms before accepting or reusing agreement. */
        in ref selected : ScenarioTerms;
        in ref receipt : Agreement;
        in ref engineer : AuthenticatedCaller;
        return attribute matches : Boolean =
            engineer.role == CallerRole::engineer and
            HasText(engineer.projectId) and HasText(engineer.principalId) and
            receipt.reviewer.role == CallerRole::engineer and
            receipt.reviewer.projectId == engineer.projectId and
            receipt.reviewer.principalId == engineer.principalId and
            HasText(receipt.reviewId) and HasText(selected.designId) and
            selected.designId == receipt.terms.designId and
            SameRevision(selected.assembly, receipt.terms.assembly) and
            HasText(selected.scenarioId) and selected.scenarioId == receipt.terms.scenarioId and
            HasText(selected.inputs) and selected.inputs == receipt.terms.inputs and
            HasText(selected.expectedBehaviour) and
            selected.expectedBehaviour == receipt.terms.expectedBehaviour and
            HasText(selected.closureFingerprint) and
            selected.closureFingerprint == receipt.terms.closureFingerprint;
    }

    calc def AllSelectedAgreed {
        doc /* Design Control checks the current selection before passing its
               ordered identifiers to EvaluateFinalValidation. Unknown settlement
               blocks another vote or run until Records confirms the result. */
        in attribute designId : String;
        in ref assembly : UC01RevisionBinding;
        in ref engineer : AuthenticatedCaller;
        in ref selected : ScenarioTerms[*] ordered;
        in ref receipts : Agreement[*] ordered;
        in attribute reconciled : Boolean;
        return attribute ready : Boolean =
            reconciled and HasText(assembly.stageName) and HasText(assembly.revisionKey) and
            HasText(assembly.fingerprint) and not selected->isEmpty() and selected->size() == receipts->size() and
            DistinctText(selected->collect { in s : ScenarioTerms; s.scenarioId }) and
            DistinctText(receipts->collect { in r : Agreement; r.reviewId }) and
            selected->forAll {
                in s : ScenarioTerms;
                s.designId == designId and SameRevision(assembly, s.assembly) and
                receipts->exists { in r : Agreement; MatchesSelection(s, r, engineer) }
            };
    }

    dependency standaloneFinalGuard from AllSelectedAgreed
        to SysengUC01Final::EvaluateFinalValidation;
    dependency standaloneAgreementCase from AllSelectedAgreed, MatchesSelection
        to SysengUC01Verification::VerifySimulationTiming;
}
