package SysengUC02PlanningVerificationExecutionCases2 {
    private import SysengUC02PlanningVerificationExecution::ExercisePlanningLifecycle;

    analysis def CheckPrerequisiteOrder :> ExercisePlanningLifecycle {
        doc /* Verify prerequisite membership and that prerequisites precede dependent tasks. */
    }
    dependency modeledVerification08 from SysengUC02Verification::VerifyPrerequisiteOrder to CheckPrerequisiteOrder;

    analysis def CheckDeterministicPlans :> ExercisePlanningLifecycle {
        doc /* Verify the same configuration has the same ordered plan projection. */
    }
    dependency modeledVerification09 from SysengUC02Verification::VerifyDeterministicPlans to CheckDeterministicPlans;

    analysis def CheckPlanReturnClosesRequest :> ExercisePlanningLifecycle {
        doc /* Verify after-success closure, refusal and a newly identified request. */
    }
    dependency modeledVerification11 from SysengUC02Verification::VerifyPlanReturnClosesRequest to CheckPlanReturnClosesRequest;

    analysis def CheckUnresolvedRuleRetryOnSameRequest :> ExercisePlanningLifecycle {
        doc /* Verify rule blockers and repair under the same accepted request. */
    }
    dependency modeledVerification13 from SysengUC02Verification::VerifyUnresolvedRuleRetryOnSameRequest to CheckUnresolvedRuleRetryOnSameRequest;

    analysis def CheckFailedSaveRetryOnSameRequest :> ExercisePlanningLifecycle {
        doc /* Verify a save failure keeps its exact candidate for the accepted retry. */
    }
    dependency modeledVerification14 from SysengUC02Verification::VerifyFailedSaveRetryOnSameRequest to CheckFailedSaveRetryOnSameRequest;
}
