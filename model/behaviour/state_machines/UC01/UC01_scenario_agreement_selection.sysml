package SysengUC01RetainedScenarioSelection {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;
    private import SysengUC01Drafts::HasText;
    private import SysengUC01Drafts::SameRevision;
    private import SysengUC01EarlyObservations::*;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreementEvidence::IsRepeatedScenarioAgreement;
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

    calc def RetainedAdmissionStillCurrent {
        doc /* Re-read authority at admission and compare it with the exact
               agreement that supplied the earlier selection. */
        in ref target : UC01EarlyTarget;
        in ref prior : UC01AcceptedEarlyScenario[0..1];
        in ref caller : AuthenticatedCaller[0..1];
        in ref owner : UC01ScenarioReviewOccurrence;
        ref live : UC01AcceptedEarlyScenario[0..1] = LiveRetainedAgreement(target, caller, owner);
        return attribute matches : Boolean = prior->notEmpty() and live->notEmpty() and
            IsRepeatedScenarioAgreement(owner.life.currentReview, prior, live);
    }

    action def SelectRetainedEarlyScenario {
        doc /* Project live retained authority into the existing selection type.
               The internal agreement keeps its precise executable closure,
               inputs and expectation for the owner. */
        in item target : UC01EarlyTarget;
        in item authenticatedEngineer : AuthenticatedCaller[0..1];
        in ref part reviewOwner : UC01ScenarioReviewOccurrence;
        out item selected : UC01EarlySelection[0..1] = ();
        out item selectedAgreement : UC01AcceptedEarlyScenario[0..1] = ();

        first start;
        then action selectLiveAgreement {
            assign selectedAgreement := LiveRetainedAgreement(target, authenticatedEngineer, reviewOwner);
            assign selected := if selectedAgreement->notEmpty() ?
                new UC01EarlySelection(target = target, scenario = selectedAgreement.verified.terms.request) else ();
        }
        then done;
    }
    dependency retainedProjection from SelectCurrentEarlyScenario to SelectRetainedEarlyScenario;
}
