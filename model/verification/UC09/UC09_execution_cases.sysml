package SysengUC09VerificationExecutionCases {
    private import SysengUC09VerificationExecution::ExerciseWorkflow;

    analysis def CheckBidirectionalFunctionActionTraces :> ExerciseWorkflow {
        doc /* Observe scoped correspondences, clarification and gaps from known modeled evidence. */
    }
    dependency modeledVerification01 from SysengUC09Verification::VerifyBidirectionalFunctionActionTraces
        to CheckBidirectionalFunctionActionTraces;

    analysis def CheckTraceSelectionAndCorrespondenceGaps :> ExerciseWorkflow {
        doc /* Observe scoped correspondences, clarification and gaps from known modeled evidence. */
    }
    dependency modeledVerification02 from SysengUC09Verification::VerifyTraceSelectionAndCorrespondenceGaps
        to CheckTraceSelectionAndCorrespondenceGaps;
}
