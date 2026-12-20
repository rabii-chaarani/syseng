package SysengUC14VerificationExecutionCases {
    private import SysengUC14VerificationExecution::ExerciseWorkflow;

    analysis def CheckScopedImplementationEvidence :> ExerciseWorkflow {
        doc /* Verify the selected version, scope and claim citations. */
    }
    dependency modeledVerification01 from SysengUC14Verification::VerifyScopedImplementationEvidence
        to CheckScopedImplementationEvidence;

    analysis def CheckBlockedCodebaseExamination :> ExerciseWorkflow {
        doc /* Verify the applicable blockers for inaccessible or ambiguous requests. */
    }
    dependency modeledVerification02 from SysengUC14Verification::VerifyBlockedCodebaseExamination
        to CheckBlockedCodebaseExamination;

    analysis def CheckPartialImplementationEvidence :> ExerciseWorkflow {
        doc /* Verify scoped evidence and explicit gaps in a partial response. */
    }
    dependency modeledVerification03 from SysengUC14Verification::VerifyPartialImplementationEvidence
        to CheckPartialImplementationEvidence;

    analysis def CheckSubmittedDraftValidationResult :> ExerciseWorkflow {
        doc /* Verify the returned content, status, findings and interruption receipts. */
    }
    dependency modeledVerification04 from SysengUC14Verification::VerifySubmittedDraftValidationResult
        to CheckSubmittedDraftValidationResult;
}
