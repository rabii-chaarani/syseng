package SysengUC03VerificationExecutionCases {
    private import SysengUC03VerificationExecution::ExerciseWorkflow;

    analysis def CheckReturnedComponentStructure :> ExerciseWorkflow {
        doc /* Verify all derived categories, including an evidenced empty category. */
    }
    dependency modeledVerification01 from SysengUC03Verification::VerifyReturnedComponentStructure
        to CheckReturnedComponentStructure;

    analysis def CheckBlockedGenerationReport :> ExerciseWorkflow {
        doc /* Verify the specific diagnostics for unresolved submissions in both modes. */
    }
    dependency modeledVerification02 from SysengUC03Verification::VerifyBlockedGenerationReport
        to CheckBlockedGenerationReport;
}
