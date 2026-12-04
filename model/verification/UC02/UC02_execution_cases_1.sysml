package SysengUC02PlanningVerificationExecutionCases1 {
    private import SysengUC02PlanningVerificationExecution::ExercisePlanningLifecycle;

    analysis def CheckRequestedRevisionAndConfiguredRules :> ExercisePlanningLifecycle {
        doc /* Verify requested revisions and configured rules for a first-build plan. */
    }
    dependency modeledVerification01 from SysengUC02Verification::VerifyRequestedRevisionAndConfiguredRules to CheckRequestedRevisionAndConfiguredRules;

    analysis def CheckPlanningResponsesReachTheirCallers :> ExercisePlanningLifecycle {
        doc /* Verify per-dispatch reply attribution and the retained caller scope. */
    }
    dependency modeledVerification02 from SysengUC02Verification::VerifyPlanningResponsesReachTheirCallers to CheckPlanningResponsesReachTheirCallers;

    analysis def CheckMissingRuleConfiguration :> ExercisePlanningLifecycle {
        doc /* Verify missing-rule advice and retry on the original request. */
    }
    dependency modeledVerification04 from SysengUC02Verification::VerifyMissingRuleConfiguration to CheckMissingRuleConfiguration;

    analysis def CheckPrerequisiteCycleRejection :> ExercisePlanningLifecycle {
        doc /* Verify cycle witnesses, closure and planning a fresh corrected revision. */
    }
    dependency modeledVerification05 from SysengUC02Verification::VerifyPrerequisiteCycleRejection to CheckPrerequisiteCycleRejection;

    analysis def CheckPlanScope :> ExercisePlanningLifecycle {
        doc /* Verify exact selected and transitive plan membership. */
    }
    dependency modeledVerification06 from SysengUC02Verification::VerifyPlanScope to CheckPlanScope;

    analysis def CheckScenarioTaskDetails :> ExercisePlanningLifecycle {
        doc /* Verify scenario outcomes and linked plan task details. */
    }
    dependency modeledVerification07 from SysengUC02Verification::VerifyScenarioTaskDetails to CheckScenarioTaskDetails;
}
