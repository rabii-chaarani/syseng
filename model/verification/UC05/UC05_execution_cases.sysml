package SysengUC05VerificationExecutionCases {
    private import SysengUC05VerificationExecution::ExerciseWorkflow;

    analysis def CheckCompleteSupportedSourceOutput :> ExerciseWorkflow {
        doc /* Verify returned file identities, exact text and implementation remaining.
               Controls exercise incorrect text and faults that suppress file delivery. */
    }
    dependency modeledVerification01 from SysengUC05Verification::VerifyCompleteSupportedSourceOutput
        to CheckCompleteSupportedSourceOutput;

    analysis def CheckPartialAndZeroFileGeneration :> ExerciseWorkflow {
        doc /* Verify partial and zero-file replies and their affected parts. */
    }
    dependency modeledVerification02 from SysengUC05Verification::VerifyPartialAndZeroFileGeneration
        to CheckPartialAndZeroFileGeneration;

    analysis def CheckUnusableCodeGenerationInputs :> ExerciseWorkflow {
        doc /* Verify unusable input blockers and a corrected request. */
    }
    dependency modeledVerification03 from SysengUC05Verification::VerifyUnusableCodeGenerationInputs
        to CheckUnusableCodeGenerationInputs;
}
