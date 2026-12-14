package SysengUC06VerificationExecutionCases {
    private import SysengUC06VerificationExecution::ExerciseWorkflow;

    analysis def CheckResolvedFeatureInvestigation :> ExerciseWorkflow {
        doc /* Observe scoped feature evidence and clarification without assuming source inspection occurred. */
    }
    dependency modeledVerification01 from SysengUC06Verification::VerifyResolvedFeatureInvestigation
        to CheckResolvedFeatureInvestigation;

    analysis def CheckFeatureSelectionAndEvidenceGaps :> ExerciseWorkflow {
        doc /* Observe scoped feature evidence and clarification without assuming source inspection occurred. */
    }
    dependency modeledVerification02 from SysengUC06Verification::VerifyFeatureSelectionAndEvidenceGaps
        to CheckFeatureSelectionAndEvidenceGaps;
}
