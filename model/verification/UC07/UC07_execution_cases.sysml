package SysengUC07VerificationExecutionCases {
    private import SysengUC07VerificationExecution::ExerciseWorkflow;

    analysis def CheckStandaloneDesignReviewMaterial :> ExerciseWorkflow {
        doc /* Observe the selected model review, retained material, blocker and explicit gaps. */
    }
    dependency modeledVerification01 from SysengUC07Verification::VerifyStandaloneDesignReviewMaterial
        to CheckStandaloneDesignReviewMaterial;

    analysis def CheckDesignReviewBlockersAndGaps :> ExerciseWorkflow {
        doc /* Observe the selected model review, retained material, blocker and explicit gaps. */
    }
    dependency modeledVerification02 from SysengUC07Verification::VerifyDesignReviewBlockersAndGaps
        to CheckDesignReviewBlockersAndGaps;
}
