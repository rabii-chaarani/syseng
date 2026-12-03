package SysengUC08Exercise {
    private import ScalarValues::String;

    item def ScenarioRequest {
        doc /* The model and scenario selected by the engineer and the inputs for this exercise. */
        attribute modelKey : String;
        attribute scenarioKey : String;
        attribute suppliedInputs : String[*] ordered nonunique;
    }

    item def RunObservations {
        doc /* Ordered observations from one invocation, including repeated values where defined. */
        attribute actionOrder : String[*] ordered nonunique;
        attribute stateChanges : String[*] ordered nonunique;
        attribute outputs : String[*] ordered nonunique;
    }

    action def CheckExercisePrerequisite {
        doc /* Read the selected model and identify the specific cause of a read failure. */
        in item selection : ScenarioRequest;
        out attribute blocker : String[0..1];
    }

    action def ResolveScenario {
        doc /* Resolve the selected scenario within the readable model or identify the selection blocker. */
        in item selection : ScenarioRequest;
        out attribute blocker : String[0..1];
        out attribute resolvedScenario : String[0..1];
    }

    action def CheckScenarioStart {
        doc /* Assess a prerequisite needed to start the resolved scenario and identify any blocker. */
        in item selection : ScenarioRequest;
        in attribute scenario : String;
        out attribute blocker : String[0..1];
    }

    action def ExecuteScenario {
        doc /* Run the resolved scenario in the selected model with the supplied
               inputs after the gateway authorizes this launch. Record
               model-defined observations as they occur, including repeats.
               Return observations for a confirmed start, including an empty
               observation record when it stops before its first observed
               step. Return a stopCause alone only when the gateway refuses
               launch or the executor establishes that execution never began.
               After a confirmed start, return observations and a stopCause if
               it stops short of completion. An unestablished start status is
               an execution error. */
        in item selection : ScenarioRequest;
        in attribute scenario : String;
        out item observed : RunObservations[0..1];
        out attribute stopCause : String[0..1];
    }
}
