package SysengUC04VerificationExecutionCases {
    private import SysengUC04VerificationExecution::ExerciseWorkflow;

    analysis def CheckScaffoldGenerationBlockers :> ExerciseWorkflow {
        doc /* Observe scaffold blockers and the result of a corrected submission. */
    }
    dependency modeledVerification02 from SysengUC04Verification::VerifyScaffoldGenerationBlockers
        to CheckScaffoldGenerationBlockers;
}
