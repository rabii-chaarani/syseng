package SysengModelReviewAndExecution {
    private import SysengUC07Lifecycle::ReviewInvocation;
    private import SysengUC08Lifecycle::ExerciseInvocationLifecycle;
    private import SysengUC10Lifecycle::VerificationAttemptLifecycle;
    private import SysengWorkflowDispatchInterface::WorkflowDispatchPort;

    part def ModelReviewAndExecution {
        doc /* Owns standalone design review, model scenario exercises and
               linked verification attempts. Uses the selected model, case
               and tested build to interpret observations and retain the
               approved outcome. */
        port work : WorkflowDispatchPort;
        part designReviewInvocation[0..*] {
            exhibit state lifecycle : ReviewInvocation;
        }
        part scenarioExerciseInvocation[0..*] {
            exhibit state lifecycle : ExerciseInvocationLifecycle;
        }
        part linkedVerificationAttempt[0..*] {
            exhibit state lifecycle : VerificationAttemptLifecycle;
        }
    }
}
