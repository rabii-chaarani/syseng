package SysengUC10VerificationExecutionCases {
    private import SysengUC10VerificationExecution::ExerciseWorkflow;

    analysis def CheckConclusiveVerdictAndExecutionProvenance :> ExerciseWorkflow {
        doc /* Verify the conclusive verdict and its attributed build, revision and observations. */
    }
    dependency modeledVerification02 from SysengUC10Verification::VerifyConclusiveVerdictAndExecutionProvenance
        to CheckConclusiveVerdictAndExecutionProvenance;

    analysis def CheckInconclusiveVerdictAndAvailableEvidence :> ExerciseWorkflow {
        doc /* Verify incomplete evidence and the exact missing prerequisite. */
    }
    dependency modeledVerification03 from SysengUC10Verification::VerifyInconclusiveVerdictAndAvailableEvidence
        to CheckInconclusiveVerdictAndAvailableEvidence;
}
