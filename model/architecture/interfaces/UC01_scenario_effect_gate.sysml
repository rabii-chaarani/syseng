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
    private import SysengUC01ScenarioAgreement::SameScenarioTerms;
    private import SysengUC01ScenarioAgreementEvidence::*;
    private import SysengUC01ScenarioRecords::*;

    calc def HasCurrentEarlyScenarioAdmission {
        doc /* After matching the protected invocation and intent, the gateway
               admits the selection only against its own current Records read. */
        in ref selected : UC01EarlySelection;
        in ref caller : AuthenticatedCaller;
        in ref live : UC01ScenarioAgreementRecord[0..1];
        return attribute current : Boolean = selected.scenario->notEmpty() and
            selected.scenario.scenarioName == selected.target.scenarioId and
            ReadScenarioAgreementAuthority(caller, selected.target, live)->notEmpty();
    }

    calc def HasCurrentEarlyScenarioEffect {
        doc /* The final guarded effect requires both the retained gateway
               admission and the current exact agreement. The new read and
               single entry consume are serialized with authority invalidation. */
        in item call : EarlySimulationCall;
        in attribute lane : EarlySimulationLaunchLane;
        in attribute designControlConnection : Boolean;
        in attribute invocationId : String;
        in item caller : AuthenticatedCaller;
        in item admission : EarlySimulationAdmissionBinding[0..1];
        in item live : UC01ScenarioAgreementRecord[0..1];
        return attribute allowed : Boolean =
            HasBoundEarlySimulationAdmission(call, lane, designControlConnection, invocationId, admission) and
            admission.scenarioAuthority->notEmpty() and
            HasCurrentEarlyScenarioAdmission(call.launch.selected, caller, live) and
            IsCurrentScenarioReview(live.review, admission.scenarioAuthority.review.offer,
                admission.scenarioAuthority.review.reviewer) and
            admission.scenarioAuthority.accepted->notEmpty() and
            IsRepeatedScenarioAgreement(live.review, admission.scenarioAuthority.accepted, live.accepted);
    }

    calc def BindAuthorizedEarlyRunnerLaunch {
        doc /* Only the live effect check supplies the runner payload. The
               gateway projects the actual target and executable closure from
               the winning agreement, never from supplied runner data. */
        in item call : EarlySimulationCall;
        in attribute lane : EarlySimulationLaunchLane;
        in attribute designControlConnection : Boolean;
        in attribute invocationId : String;
        in item caller : AuthenticatedCaller;
        in item admission : EarlySimulationAdmissionBinding[0..1];
        in item live : UC01ScenarioAgreementRecord[0..1];
        return item launch : EarlySimulationRunnerLaunch[0..1] =
            if HasCurrentEarlyScenarioEffect(call, lane, designControlConnection, invocationId, caller, admission, live) ?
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
