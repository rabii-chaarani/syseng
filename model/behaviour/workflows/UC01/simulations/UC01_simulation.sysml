package SysengUC01Simulation {
    private import ScalarValues::*;
    private import SysengUC01Drafts::*;
    private import SysengDesignTypes::SimulationRequest;

    enum def UC01ExecutionState {
        doc /* Status observed for one requested scenario run. */
        enum completed;
        enum failed;
        enum timedOut;
        enum unavailable;
    }

    item def UC01AgreedScenario {
        doc /* One agreed scenario identity, on-demand request, and observed run. */
        attribute scenarioId : String;
        item request : SimulationRequest;
        item observedRevision : UC01RevisionBinding;
        attribute disposition : UC01ExecutionState;
        attribute expectedBehaviourObserved : Boolean default = false;
    }

    item def UC01SimulationEvidence {
        doc /* The observed scenario result on the selected revision. */
        item scenario : UC01AgreedScenario;
        attribute outcome : UC01Outcome;
        attribute reason : String;
    }

    action def ExecuteSimulation {
        doc /* Runs a selected scenario and checks its observed revision and result. */
        in item requested : UC01AgreedScenario;
        in item targetRevision : UC01RevisionBinding;
        out item runEvidence : UC01SimulationEvidence;
        first start;
        then action runScenario {
            assign runEvidence := new UC01SimulationEvidence(
                scenario = requested, outcome = UC01Outcome::accepted, reason = "");
            if not SameRevision(requested.observedRevision, targetRevision) {
                assign runEvidence.outcome := UC01Outcome::blocked;
                assign runEvidence.reason := "scenario evidence is for a different revision";
            } else if requested.disposition == UC01ExecutionState::timedOut {
                assign runEvidence.outcome := UC01Outcome::timedOut;
                assign runEvidence.reason := "scenario execution timed out";
            } else if requested.disposition == UC01ExecutionState::unavailable {
                assign runEvidence.outcome := UC01Outcome::unavailable;
                assign runEvidence.reason := "scenario execution is unavailable";
            } else if requested.disposition != UC01ExecutionState::completed or
                not requested.expectedBehaviourObserved {
                assign runEvidence.outcome := UC01Outcome::failed;
                assign runEvidence.reason := "agreed simulation did not complete with expected behaviour";
            }
        }
        then done;
    }

    action def RunEarlySimulation {
        doc /* Evaluates supplied early-run observations. The separate governed workflow establishes
               engineer intent and observes the run before using this evaluator. */
        in attribute requester : UC01Actor default = UC01Actor::agent;
        in item scenario : UC01AgreedScenario;
        in item currentRevision : UC01RevisionBinding;
        out item earlyEvidence : UC01SimulationEvidence[0..1] = ();

        action executeRequestedSimulation : ExecuteSimulation {
            in item :>> requested = scenario;
            in item :>> targetRevision = currentRevision;
        }
        action reportScenario {
            assign earlyEvidence := executeRequestedSimulation.runEvidence;
        } then done;
        action clearPrevious {
            assign earlyEvidence := ();
        }

        first start;
        then clearPrevious;
        succession first clearPrevious then requestRoute;
        decide requestRoute;
        if requester == UC01Actor::engineer then executeRequestedSimulation;
        else done;
        succession first executeRequestedSimulation then reportScenario;
    }
}

package SysengUC01SimulationBatch {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::DistinctText;
    private import SysengUC01Simulation::*;

    item def UC01SimulationBatch {
        doc /* The collected agreed runs and the first blocking diagnostic. */
        item results : UC01SimulationEvidence[0..*] ordered;
        attribute reason : String;
    }

    calc def RunForId {
        doc /* Selects the observation belonging to one agreed scenario. */
        in ref observations : UC01AgreedScenario[*] ordered;
        in attribute scenarioKey : String;
        return ref matched : UC01AgreedScenario[0..1] = observations->select {
            in run : UC01AgreedScenario;
            run.scenarioId == scenarioKey
        };
    }

    action def ExecuteAgreedScenarios {
        doc /* Runs each agreed scenario in order and retains exact revision evidence. */
        in attribute agreedIds : String[0..*] ordered;
        in item observations : UC01AgreedScenario[0..*] ordered;
        in item fullRevision : UC01RevisionBinding;
        out item finalObservations : UC01SimulationBatch;
        attribute position : Integer = 1;

        action simulate : ExecuteSimulation {
            in item :>> requested = RunForId(observations, agreedIds#(position));
            in item :>> targetRevision = fullRevision;
        }
        action startScenarios {
            assign position := 1;
            assign finalObservations := new UC01SimulationBatch(results = (), reason = "");
        }
        action missingScenarioEvidence {
            assign finalObservations.reason := "the agreed scenario set or its observed runs are incomplete";
        } then done;
        action recordScenario {
            assign finalObservations.results := (finalObservations.results, simulate.runEvidence);
            if finalObservations.reason == "" and simulate.runEvidence.outcome != UC01Outcome::accepted {
                assign finalObservations.reason := simulate.runEvidence.reason;
            }
            assign position := position + 1;
        }

        first start;
        then startScenarios;
        succession first startScenarios then scenarioSetRoute;
        decide scenarioSetRoute;
        if not agreedIds->isEmpty() and DistinctText(agreedIds) and
           agreedIds->size() == observations->size() and
           DistinctText(observations->collect { in run : UC01AgreedScenario; run.scenarioId }) and
           agreedIds->forAll { in scenarioKey : String; not RunForId(observations, scenarioKey)->isEmpty() }
           then nextScenario;
        else missingScenarioEvidence;
        merge nextScenario;
        then decide runRoute;
        if position <= agreedIds->size() then simulate;
        else done;
        succession first simulate then recordScenario;
        succession first recordScenario then nextScenario;
    }
}
