package SysengUC15VerificationExecutionCases {
    private import SysengUC15VerificationExecution::ExerciseWorkflow;

    analysis def CheckToolAndWorkflowCheckBeforeEffect :> ExerciseWorkflow {
        doc /* Verify admission and effect outcomes for the exact current attempt. */
    }
    dependency modeledVerification01 from SysengUC15Verification::VerifyToolAndWorkflowCheckBeforeEffect
        to CheckToolAndWorkflowCheckBeforeEffect;

    analysis def CheckBypassBlockedAndExplained :> ExerciseWorkflow {
        doc /* Verify attempt-specific reports and zero effects for modeled bypasses. */
    }
    dependency modeledVerification02 from SysengUC15Verification::VerifyBypassBlockedAndExplained
        to CheckBypassBlockedAndExplained;

    analysis def CheckUnavailableWorkflowOrToolBlocksOperation :> ExerciseWorkflow {
        doc /* Verify unavailable prerequisites and zero effects on both modeled routes. */
    }
    dependency modeledVerification03 from SysengUC15Verification::VerifyUnavailableWorkflowOrToolBlocksOperation
        to CheckUnavailableWorkflowOrToolBlocksOperation;

}
