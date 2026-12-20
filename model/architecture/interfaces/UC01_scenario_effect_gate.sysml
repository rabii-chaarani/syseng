package SysengUC01ScenarioEffectGate {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengUC01Drafts::HasText;
    private import SysengUC01Drafts::SameRevision;
    private import SysengUC01Checks::CheckedInputsMatch;
    private import SysengUC01EarlyObservations::*;
    private import SysengUC01EarlySimulationInterface::*;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreement::SameScenarioTerms;
    private import SysengUC01ScenarioAgreementEvidence::*;
    private import SysengUC01ScenarioRecords::*;
    private import SysengUC01RetainedScenarioSelection::LiveRetainedAgreement;

    dependency liveOwnerRead from HasCurrentEarlyScenarioAdmission, HasCurrentEarlyScenarioEffect
        to LiveRetainedAgreement;

    calc def HasCurrentEarlyScenarioAdmission {
        doc /* After matching the protected invocation and intent, the gateway
               binds the projected scenario and the selection-time witness to
               the exact offer and executable terms in both the current owner
               agreement and its own independent Records read. Neither read
               supplies authority while the other is absent or differs. */
        in ref selected : UC01EarlySelection;
        in ref atSelection : UC01AcceptedEarlyScenario[0..1];
        in ref caller : AuthenticatedCaller;
        in ref live : UC01ScenarioAgreementRecord[0..1];
        in ref ownerAuthority : UC01AcceptedEarlyScenario[0..1];
        ref authority : UC01ScenarioAgreementRecord[0..1] =
            ReadScenarioAgreementAuthority(caller, selected.target, live);
        return attribute current : Boolean = selected.scenario->notEmpty() and
            selected.scenario.scenarioName == selected.target.scenarioId and
            atSelection->notEmpty() and authority->notEmpty() and ownerAuthority->notEmpty() and
            MatchesCurrentScenarioAgreement(authority.review, atSelection, authority.accepted) and
            MatchesCurrentScenarioAgreement(authority.review, ownerAuthority, authority.accepted);
    }

    calc def HasCurrentEarlyScenarioEffect {
        doc /* The final guarded effect requires both the retained gateway
               admission and fresh, independently observed owner and Records
               authority. The two reads and the single entry consume are
               serialized with authority invalidation. A queued retirement
               cannot leave entry eligible after the owner invalidates it. */
        in item call : EarlySimulationCall;
        in attribute lane : EarlySimulationLaunchLane;
        in attribute designControlConnection : Boolean;
        in attribute invocationId : String;
        in item caller : AuthenticatedCaller;
        in item admission : EarlySimulationAdmissionBinding[0..1];
        in item live : UC01ScenarioAgreementRecord[0..1];
        in item ownerAuthority : UC01AcceptedEarlyScenario[0..1];
        return attribute allowed : Boolean =
            HasBoundEarlySimulationAdmission(call, lane, designControlConnection, invocationId, admission) and
            admission.scenarioAuthority->notEmpty() and
            HasCurrentEarlyScenarioAdmission(call.launch.selected, admission.scenarioAuthority.accepted,
                caller, live, ownerAuthority) and
            IsCurrentScenarioReview(live.review, admission.scenarioAuthority.review.offer,
                admission.scenarioAuthority.review.reviewer);
    }

    calc def BindAuthorizedEarlyRunnerLaunch {
        doc /* The gateway uses this binding inside the owner-ordered effect
               gate, with its own unconsumed admission and fresh owner and
               Records reads. A successful binding marks the invocation's
               entry used in the same authorization and entry decision.
               That invocation remains ineligible on replay or re-admission.
               The winning agreement supplies the exact runner payload. */
        in item call : EarlySimulationCall;
        in attribute lane : EarlySimulationLaunchLane;
        in attribute designControlConnection : Boolean;
        in attribute invocationId : String;
        in item caller : AuthenticatedCaller;
        in item admission : EarlySimulationAdmissionBinding[0..1];
        in item live : UC01ScenarioAgreementRecord[0..1];
        in item ownerAuthority : UC01AcceptedEarlyScenario[0..1];
        return item launch : EarlySimulationRunnerLaunch[0..1] =
            if HasCurrentEarlyScenarioEffect(call, lane, designControlConnection, invocationId,
                caller, admission, live, ownerAuthority) ?
                new EarlySimulationRunnerLaunch(target = call.launch.selected.target,
                    agreedScenario = live.accepted.verified.terms.request,
                    executableScenario = live.accepted.verified)
            else ();
    }

    calc def MatchesBoundEarlyRunnerLaunch {
        doc /* Verify the submitted runner payload against the gateway's own
               effect-bound payload before dispatch, including its exact closure
               and canonical inputs and expectation. */
        in ref bound : EarlySimulationRunnerLaunch[0..1];
        in ref proposed : EarlySimulationRunnerLaunch[0..1];
        return attribute matches : Boolean = bound->notEmpty() and proposed->notEmpty() and
            bound.executableScenario->notEmpty() and proposed.executableScenario->notEmpty() and
            SameEarlyTarget(bound.target, proposed.target) and
            bound.agreedScenario.scenarioName == proposed.agreedScenario.scenarioName and
            SameRevision(bound.executableScenario.revision, proposed.executableScenario.revision) and
            CheckedInputsMatch(bound.executableScenario.checkedInputs, proposed.executableScenario.checkedInputs, 1) and
            SameScenarioTerms(bound.executableScenario.terms, proposed.executableScenario.terms);
    }

    calc def MatchesExecutedEarlyScenario {
        doc /* Independently observed entry must establish the actual executable
               scope, inputs and qualified scenario for the authorized target. */
        in ref bound : EarlySimulationRunnerLaunch[0..1];
        in ref launch : EarlySimulationRunnerLaunch;
        in ref materializedModel : BoundModelSelection;
        in ref observed : EarlySimulationRunnerStart[0..1];
        return attribute matches : Boolean = MatchesBoundEarlyRunnerLaunch(bound, launch) and
            observed->notEmpty() and observed.observedClosure->notEmpty() and
            HasText(observed.run.runId) and SameEarlyTarget(launch.target, observed.run.target) and
            HasText(materializedModel.scope.projectId) and HasText(materializedModel.scope.snapshotId) and
            materializedModel.scope.projectId == launch.executableScenario.terms.base.scope.projectId and
            observed.model.scope.projectId == materializedModel.scope.projectId and
            observed.model.scope.snapshotId == materializedModel.scope.snapshotId and
            HasText(materializedModel.modelEntry) and
            materializedModel.modelEntry == launch.executableScenario.terms.base.modelEntry and
            observed.model.modelEntry == materializedModel.modelEntry and
            launch.target.scenarioId == launch.executableScenario.terms.request.scenarioName and
            launch.agreedScenario.scenarioName == launch.executableScenario.terms.request.scenarioName and
            SameRevision(launch.target.revision, observed.observedClosure.revision) and
            SameRevision(launch.executableScenario.revision, observed.observedClosure.revision) and
            CheckedInputsMatch(launch.executableScenario.checkedInputs, observed.observedClosure.checkedInputs, 1) and
            SameScenarioTerms(launch.executableScenario.terms, observed.observedClosure.terms);
    }
}
