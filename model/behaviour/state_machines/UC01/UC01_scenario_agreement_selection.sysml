package SysengUC01RetainedScenarioSelection {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;
    private import SysengUC01Drafts::HasText;
    private import SysengUC01Drafts::SameRevision;
    private import SysengUC01EarlyObservations::*;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreementEvidence::MatchesCurrentScenarioAgreement;
    private import SysengUC01ScenarioAgreementEvidence::IsCurrentScenarioAgreement;
    private import SysengUC01ScenarioAgreementOwner::UC01ScenarioReviewOccurrence;

    calc def LiveRetainedAgreement {
        doc /* Only Design Control's current exact offer supplies matching
               authority to an identified authenticated project engineer. */
        in ref target : UC01EarlyTarget;
        in ref caller : AuthenticatedCaller[0..1];
        in ref owner : UC01ScenarioReviewOccurrence;
        return ref agreement : UC01AcceptedEarlyScenario[0..1] =
            if not owner.life.invalidated and owner.life.retainedAgreement->notEmpty() and
                caller->notEmpty() and caller.role == CallerRole::engineer and HasText(caller.principalId) and
                caller.projectId == owner.life.currentReview.reviewer.projectId and
                IsIdentifiedEarlyTarget(target) and
                IsCurrentScenarioAgreement(owner.life.currentReview, owner.life.retainedAgreement) and
                SameRevision(target.revision, owner.life.currentReview.offer.draft.revision) and
                target.scenarioId == owner.life.retainedAgreement.verified.terms.request.scenarioName
            ? owner.life.retainedAgreement else ();
    }

    calc def RetainedSelectionStillCurrent {
        doc /* Re-read owner authority at the admission or effect boundary and
               compare it with the exact agreement that supplied this invocation. */
        in ref target : UC01EarlyTarget;
        in ref prior : UC01AcceptedEarlyScenario[0..1];
        in ref caller : AuthenticatedCaller[0..1];
        in ref owner : UC01ScenarioReviewOccurrence;
        ref live : UC01AcceptedEarlyScenario[0..1] = LiveRetainedAgreement(target, caller, owner);
        return attribute matches : Boolean = prior->notEmpty() and live->notEmpty() and
            MatchesCurrentScenarioAgreement(owner.life.currentReview, prior, live);
    }

    calc def ProjectEarlyScenarioSelection {
        doc /* Resolve the qualified scenario from the independently read agreement. */
        in ref target : UC01EarlyTarget;
        in ref agreement : UC01AcceptedEarlyScenario[0..1];
        return item selected : UC01EarlySelection[0..1] =
            if agreement->notEmpty() ?
                new UC01EarlySelection(target = target, scenario = agreement.verified.terms.request) else ();
    }

    dependency selectionAuthority from SelectCurrentEarlyScenario to LiveRetainedAgreement, ProjectEarlyScenarioSelection;
    dependency governedCurrentness from AdmitEarlySimulation, StartGovernedEarlySimulation to RetainedSelectionStillCurrent;
}
