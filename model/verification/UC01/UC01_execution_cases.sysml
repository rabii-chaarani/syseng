package SysengUC01DesignVerificationExecutionCases {
    private import SysengUC01DesignVerificationExecution::ExerciseDesign;

    analysis def CheckUseOfApprovedDecisions :> ExerciseDesign {
        doc /* Verify the workflow's current evidence requirements and decision responses at later stages. */
    }
    dependency modeledVerification03 from SysengUC01Verification::VerifyUseOfApprovedDecisions
        to CheckUseOfApprovedDecisions;

    analysis def CheckValidationBeforeApproval :> ExerciseDesign {
        doc /* Verify validation failures stay blocked and a corrected draft reaches approval. */
    }
    dependency modeledVerification05 from SysengUC01Verification::VerifyValidationBeforeApproval
        to CheckValidationBeforeApproval;

    analysis def CheckApprovalOfTheExactDraft :> ExerciseDesign {
        doc /* Verify the review locks to the offered identity, current draft and engineer decision. */
    }
    dependency modeledVerification06 from SysengUC01Verification::VerifyApprovalOfTheExactDraft
        to CheckApprovalOfTheExactDraft;

    analysis def CheckResponseToWithheldApproval :> ExerciseDesign {
        doc /* Verify outcomes for each applicable kind of withheld review. */
    }
    dependency modeledVerification07 from SysengUC01Verification::VerifyResponseToWithheldApproval
        to CheckResponseToWithheldApproval;

    analysis def CheckReassessmentOfDependentStages :> ExerciseDesign {
        doc /* Verify downstream reassessment and unaffected approvals on a revised stage. */
    }
    dependency modeledVerification08 from SysengUC01Verification::VerifyReassessmentOfDependentStages
        to CheckReassessmentOfDependentStages;

    analysis def CheckCompletionConditions :> ExerciseDesign {
        doc /* Verify modeled completion requires each gate and the exact final approval. */
    }
    dependency modeledVerification10 from SysengUC01Verification::VerifyCompletionConditions
        to CheckCompletionConditions;

    analysis def CheckAgentEditAuthorisation :> ExerciseDesign {
        doc /* Verify scoped edit decisions and working model evidence. */
    }
    dependency modeledVerification11 from SysengUC01Verification::VerifyAgentEditAuthorisation
        to CheckAgentEditAuthorisation;

    analysis def CheckTheCompleteDesignWorkflow :> ExerciseDesign {
        doc /* Verify the complete modeled design path with retained observable evidence. */
    }
    dependency modeledVerificationE2E from SysengUC01Verification::VerifyTheCompleteDesignWorkflow
        to CheckTheCompleteDesignWorkflow;
}
