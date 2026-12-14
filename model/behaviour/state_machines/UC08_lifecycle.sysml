package SysengUC08Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC08Exercise::ScenarioRequest;
    private import SysengUC08Exercise::RunObservations;
    private import SysengUC08Workflow::ExerciseScenarioWorkflow;

    item def ExerciseResult {
        doc /* The two optional outputs retained together after one workflow execution. */
        attribute reason : String[0..1];
        ref observations : RunObservations[0..1];
    }

    state def ExerciseInvocationLifecycle {
        doc /* Submission creates one instance with its own fixed request.
               Each terminal state retains the reply of its single execution. */
        in item submitted : ScenarioRequest;
        ref item reply : ExerciseResult[0..1];

        entry; then evaluating;
        state evaluating {
            do action evaluate {
                first start;
                then action run : ExerciseScenarioWorkflow {
                    in item :>> request = submitted;
                }
                then action retainReply {
                    assign reply := new ExerciseResult(reason = run.reason, observations = run.observations);
                }
                then done;
            }
        }

        transition rejectStart first evaluating
            if reply.reason->notEmpty() and reply.observations->isEmpty() then blockedBeforeStart;
        transition finishExercise first evaluating
            if reply.reason->isEmpty() and reply.observations->notEmpty() then completed;
        transition interruptExercise first evaluating
            if reply.reason->notEmpty() and reply.observations->notEmpty() then interrupted;

        state blockedBeforeStart;
        state completed;
        state interrupted;
    }

    dependency from ExerciseInvocationLifecycle::rejectStart to
        SysengUC08Verification::VerifyScenarioExecutionStartBlockers;
    dependency from ExerciseInvocationLifecycle::finishExercise to
        SysengUC08Verification::VerifyStandaloneScenarioExecution;
    dependency from ExerciseInvocationLifecycle::interruptExercise to
        SysengUC08Verification::VerifyInterruptedScenarioEvidence;
}
