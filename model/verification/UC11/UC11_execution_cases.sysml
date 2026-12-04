package SysengUC11VerificationExecutionCases {
    private import SysengUC11VerificationExecution::ExerciseWorkflow;

    analysis def CheckChangedFileTestSelections :> ExerciseWorkflow {
        doc /* Verify complete action membership and each basis for the selected paths. */
    }
    dependency modeledVerification01 from SysengUC11Verification::VerifyChangedFileTestSelections
        to CheckChangedFileTestSelections;

    analysis def CheckTestSelectionGapsAndRetention :> ExerciseWorkflow {
        doc /* Verify gap attribution, empty results and the clarified scope. */
    }
    dependency modeledVerification02 from SysengUC11Verification::VerifyTestSelectionGapsAndRetention
        to CheckTestSelectionGapsAndRetention;
}
