package SysengUC12VerificationExecutionCases {
    private import SysengUC12VerificationExecution::ExerciseWorkflow;

    analysis def CheckChangeImpactAndDependencyPaths :> ExerciseWorkflow {
        doc /* Verify direct and downstream effects with path witnesses for the submitted state. */
    }
    dependency modeledVerification01 from SysengUC12Verification::VerifyChangeImpactAndDependencyPaths
        to CheckChangeImpactAndDependencyPaths;

    analysis def CheckImpactGapsAndRetention :> ExerciseWorkflow {
        doc /* Verify unsupported inputs, retained evidence and new clarified results. */
    }
    dependency modeledVerification02 from SysengUC12Verification::VerifyImpactGapsAndRetention
        to CheckImpactGapsAndRetention;
}
