package SysengUC05SourceBindingInterface {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::*;
    private import SysengModelEvidenceInterface::ModelEvidenceResult;
    private import SysengRepositoryEvidenceInterface::*;
    private import SysengUC05SourceEvidenceInterface::GoModuleStatus;

    calc def MatchesGenerationExchange {
        doc /* The gateway supplies its current trusted outstanding exchange
               and consumes it on acceptance. A consumed exchange is absent. */
        in item expected : EvidenceExchange[0..1];
        in item observed : EvidenceExchange[0..1];
        return attribute matches : Boolean =
            if expected->isEmpty() or observed->isEmpty() ? false
            else expected.invocationId == observed.invocationId
                and expected.requestId == observed.requestId;
    }

    calc def AcceptsSourceGenerationFacts {
        doc /* Check the response scope and entry before using projected facts. */
        in item selected : BoundModelSelection;
        in item outstanding : EvidenceExchange[0..1];
        in item observed : ModelEvidenceResult[0..1];
        return attribute accepted : Boolean =
            if observed->isEmpty() ? false
            else if observed.sourceGeneration->isEmpty() or observed.sourceGenerationReadFailure->notEmpty()
                or observed.blocker->notEmpty() ? false
            else MatchesGenerationExchange(outstanding, observed.exchange)
                and MatchesEvidenceScope(selected.scope, observed.scope)
                and MatchesEvidenceScope(selected.scope, observed.sourceGeneration.selection.scope)
                and selected.modelEntry == observed.sourceGeneration.selection.modelEntry;
    }

    calc def AcceptsSourceGenerationReadFailure {
        doc /* A verified failure reading this entry supports the unusable-model reply. */
        in item selected : BoundModelSelection;
        in item outstanding : EvidenceExchange[0..1];
        in item observed : ModelEvidenceResult[0..1];
        return attribute accepted : Boolean =
            if observed->isEmpty() ? false
            else if observed.sourceGenerationReadFailure->isEmpty() or observed.sourceGeneration->notEmpty()
                or observed.blocker->notEmpty() ? false
            else MatchesGenerationExchange(outstanding, observed.exchange)
                and MatchesEvidenceScope(selected.scope, observed.scope)
                and MatchesEvidenceScope(selected.scope, observed.sourceGenerationReadFailure.scope);
    }

    calc def MatchesGoModuleEvidence {
        doc /* Both module outcomes must describe the assessed package directory. */
        in item selected : BoundModelSelection;
        in item outstanding : EvidenceExchange[0..1];
        in attribute packageDirectory : String;
        in item observed : RepositoryEvidenceResult[0..1];
        return attribute accepted : Boolean =
            if observed->isEmpty() ? false
            else if observed.goModule->isEmpty() ? false
            else MatchesGenerationExchange(outstanding, observed.exchange)
                and MatchesEvidenceScope(selected.scope, observed.scope)
                and packageDirectory == observed.goModule.packageDirectory;
    }

    calc def AcceptsGoModuleIdentity {
        doc /* Only a resolved module declaration authorizes a Go import path. */
        in item selected : BoundModelSelection;
        in item outstanding : EvidenceExchange[0..1];
        in attribute packageDirectory : String;
        in item observed : RepositoryEvidenceResult[0..1];
        return attribute accepted : Boolean =
            if not MatchesGoModuleEvidence(selected, outstanding, packageDirectory, observed) ? false
            else observed.goModule.status == GoModuleStatus::resolved and observed.goModule.root->notEmpty()
                and observed.goModule.modulePath->notEmpty() and observed.goModule.modulePath != ""
                and observed.goModule.gap->isEmpty();
    }

    calc def AcceptsGoModuleGap {
        doc /* An attributable lack of module identity affects outputs that need it. */
        in item selected : BoundModelSelection;
        in item outstanding : EvidenceExchange[0..1];
        in attribute packageDirectory : String;
        in item observed : RepositoryEvidenceResult[0..1];
        return attribute accepted : Boolean =
            if not MatchesGoModuleEvidence(selected, outstanding, packageDirectory, observed) ? false
            else observed.goModule.status == GoModuleStatus::unavailable and observed.goModule.root->isEmpty()
                and observed.goModule.modulePath->isEmpty() and observed.goModule.gap->notEmpty();
    }
}
