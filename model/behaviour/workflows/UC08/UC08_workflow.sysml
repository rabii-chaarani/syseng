package SysengUC08Workflow {
    private import ScalarValues::String;
    private import SequenceFunctions::isEmpty;
    private import SysengUC08Exercise::*;

    action def ExerciseScenarioWorkflow {
        doc /* One standalone exercise. Each check returns its specific blocker
               when it fails. A subsequent submission starts a fresh exercise. */
        in item request : ScenarioRequest;
        out attribute reason : String[0..1];
        out item observations : RunObservations[0..1];

        first start;
        then action readModel : CheckExercisePrerequisite { in item :>> selection = request; }
        then readRoute;
        decide readRoute;
            if readModel.blocker->isEmpty() then resolveSelection;
            else reportUnreadable;
        action reportUnreadable { assign reason := readModel.blocker; }
        then done;

        action resolveSelection : ResolveScenario { in item :>> selection = request; }
        then selectionRoute;
        decide selectionRoute;
            if resolveSelection.blocker->isEmpty() then checkInputs;
            else reportSelection;
        action reportSelection { assign reason := resolveSelection.blocker; }
        then done;

        action checkInputs : CheckScenarioStart {
            in item :>> selection = request;
            in attribute :>> scenario = resolveSelection.resolvedScenario;
        }
        then inputRoute;
        decide inputRoute;
            if checkInputs.blocker->isEmpty() then checkStartBehaviour;
            else reportMissingInput;
        action reportMissingInput { assign reason := checkInputs.blocker; }
        then done;

        action checkStartBehaviour : CheckScenarioStart {
            doc /* Check only behaviour needed to begin the selected scenario. */
            in item :>> selection = request;
            in attribute :>> scenario = resolveSelection.resolvedScenario;
        }
        then behaviourRoute;
        decide behaviourRoute;
            if checkStartBehaviour.blocker->isEmpty() then runScenario;
            else reportMissingBehaviour;
        action reportMissingBehaviour { assign reason := checkStartBehaviour.blocker; }
        then done;

        action runScenario : ExecuteScenario {
            in item :>> selection = request;
            in attribute :>> scenario = resolveSelection.resolvedScenario;
        }
        then runRoute;
        decide runRoute;
            if runScenario.observed->isEmpty() and not runScenario.stopCause->isEmpty() then reportLaunchFailure;
            if not runScenario.observed->isEmpty() and runScenario.stopCause->isEmpty() then returnCompleted;
            if not runScenario.observed->isEmpty() and not runScenario.stopCause->isEmpty() then reportInterruption;
        action reportLaunchFailure {
            assign reason := runScenario.stopCause;
        }
        then done;
        action returnCompleted { assign observations := runScenario.observed; }
        then done;
        action reportInterruption {
            assign reason := runScenario.stopCause;
            assign observations := runScenario.observed;
        }
        then done;
    }
}
