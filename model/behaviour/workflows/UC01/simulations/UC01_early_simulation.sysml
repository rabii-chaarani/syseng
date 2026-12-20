package SysengUC01EarlySimulation {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01EarlyObservations::*;
    private import SysengUC01Simulation::*;

    action def RunRequestedEarlySimulation {
        doc /* A separate, explicit engineer operation on one current design revision and
               agreed scenario. It returns early evidence without writing design approvals or
               final-validation evidence. Recovery requires a fresh explicit invocation. */
        in item requested : UC01EarlyTarget;
        out attribute outcome : UC01Outcome = UC01Outcome::unavailable;
        out attribute reason : String = "";
        out item started : UC01EarlyStart[0..1] = ();
        out item earlyEvidence : UC01SimulationEvidence[0..1] = ();

        first start;
        then action observeIntent : ObserveEarlyEngineerIntent {
            in item :>> target = requested;
        }
        then intentRoute;
        decide intentRoute;
        if observeIntent.intent->notEmpty() and observeIntent.intent.requester == UC01Actor::engineer and
            observeIntent.intent.explicitlyRequested == true and observeIntent.intent.authenticatedAndAuthorized == true and
            SameEarlyTarget(requested, observeIntent.intent.target) then selectScenario;
        else refuseRequest;
        action refuseRequest {
            assign outcome := UC01Outcome::rejected;
            assign reason := "explicit authorized engineer intent for this attempt is required";
        } then done;

        action selectScenario : SelectCurrentEarlyScenario {
            in item :>> target = requested;
        }
        then selectionRoute;
        decide selectionRoute;
        if selectScenario.selected->isEmpty() then reportMissingSelection;
        if selectScenario.selected->notEmpty() and not SameEarlyTarget(requested, selectScenario.selected.target) then reportStaleSelection;
        if selectScenario.selected.scenario->notEmpty() and
            SameEarlyTarget(requested, selectScenario.selected.target) and
            selectScenario.atSelection->notEmpty() and
            selectScenario.atSelection.verified.terms.request.scenarioName == requested.scenarioId and
            selectScenario.selected.scenario.scenarioName == requested.scenarioId then admitExecution;
        else reportMissingSelection;
        action reportMissingSelection {
            assign reason := "a current design revision or unique agreed scenario is unavailable";
        } then done;
        action reportStaleSelection {
            assign outcome := UC01Outcome::blocked;
            assign reason := "the requested revision or scenario differs from the current agreement";
        } then done;

        action admitExecution : AdmitEarlySimulation {
            in item :>> selected = selectScenario.selected;
            in item :>> atSelection = selectScenario.atSelection;
            in item :>> intent = observeIntent.intent;
        }
        then admissionRoute;
        decide admissionRoute;
        if admitExecution.admitted->notEmpty() and SameEarlyTarget(requested, admitExecution.admitted) then launchScenario;
        else reportRefusedAdmission;
        action reportRefusedAdmission {
            assign outcome := UC01Outcome::blocked;
            assign reason := "governed start admission for this attempt is unavailable or stale";
        } then done;

        action launchScenario : StartGovernedEarlySimulation {
            in item :>> selected = selectScenario.selected;
            in item :>> atSelection = selectScenario.atSelection;
            in item :>> admitted = admitExecution.admitted;
        }
        then startRoute;
        decide startRoute;
        if launchScenario.observedStart->notEmpty() and HasEarlyIdentity(launchScenario.observedStart.runId) and
            SameEarlyTarget(requested, launchScenario.observedStart.target) then retainStart;
        else refusalRoute;
        decide refusalRoute;
        if launchScenario.observedRefusal->notEmpty() and
            SameEarlyTarget(requested, launchScenario.observedRefusal.target) then reportRefusalAtEntry;
        else reportUnverifiedStart;
        action reportRefusalAtEntry {
            assign outcome := UC01Outcome::blocked;
            assign reason := if HasText(launchScenario.diagnostic) ? launchScenario.diagnostic
                else "the governed start was refused at the simulator entry gate";
        } then done;
        action reportUnverifiedStart {
            assign reason := if HasText(launchScenario.diagnostic) ? launchScenario.diagnostic
                else "no simulator start was established for this attempt";
        } then done;
        action retainStart { assign started := launchScenario.observedStart; }
        then action observeTerminal : ObserveEarlySimulationTerminal {
            in item :>> run = started;
        }
        then terminalRoute;
        decide terminalRoute;
        if observeTerminal.terminal->notEmpty() and HasEarlyIdentity(started.runId) and
            HasEarlyIdentity(observeTerminal.terminal.run.runId) and observeTerminal.terminal.run.runId == started.runId and
            SameEarlyTarget(started.target, observeTerminal.terminal.run.target) and
            (observeTerminal.terminal.disposition == UC01ExecutionState::completed or
                observeTerminal.terminal.disposition == UC01ExecutionState::failed or
                observeTerminal.terminal.disposition == UC01ExecutionState::timedOut or
                observeTerminal.terminal.disposition == UC01ExecutionState::unavailable) and
            (observeTerminal.terminal.expectedBehaviourObserved == true or
                observeTerminal.terminal.expectedBehaviourObserved == false) then evaluateEvidence;
        else reportUnverifiedTerminal;
        action reportUnverifiedTerminal {
            assign reason := "the simulator started and attributable terminal evidence is unavailable";
        } then done;

        action evaluateEvidence : RunEarlySimulation {
            in attribute :>> requester = UC01Actor::engineer;
            in item :>> scenario = new UC01AgreedScenario(
                scenarioId = started.target.scenarioId, request = selectScenario.selected.scenario,
                observedRevision = observeTerminal.terminal.run.target.revision,
                disposition = observeTerminal.terminal.disposition,
                expectedBehaviourObserved = observeTerminal.terminal.expectedBehaviourObserved);
            in item :>> currentRevision = selectScenario.selected.target.revision;
        }
        then action reportEvidence {
            assign earlyEvidence := evaluateEvidence.earlyEvidence;
            assign outcome := earlyEvidence.outcome;
            assign reason := if outcome != UC01Outcome::accepted and HasText(observeTerminal.terminal.diagnostic) ?
                observeTerminal.terminal.diagnostic else earlyEvidence.reason;
        } then done;
    }

}
