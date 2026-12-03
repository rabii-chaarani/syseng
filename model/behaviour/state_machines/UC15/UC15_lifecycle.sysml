package SysengUC15Lifecycle {
    private import SysengUC15AttemptEvidence::AttemptEvidence;
    private import SysengUC15Workflow::EnforceOperationWorkflow;

    state def UC15AttemptLifecycle :> AttemptEvidence {
        doc /* Instantiate once for each observed attempt, including a retry.
               Bind its current admission evidence and its ordered effect observations. */
        entry; then evaluating;
        state evaluating {
            entry action evaluate {
                first start;
                then action run : EnforceOperationWorkflow {
                    in item :>> attempt = admission;
                    in item :>> effects = proposedEffects;
                }
                then action retainResult {
                    assign replyTo := run.replyTo;
                    assign decision := run.decision;
                    assign effectOutcomes := run.effectOutcomes;
                }
                then done;
            }
        }

        transition complete first evaluating if decision == "passed" then completedAfterPass;
        transition blockAttempt first evaluating if decision != "passed" then blocked;
        state completedAfterPass;
        state blocked;
    }

    dependency from UC15AttemptLifecycle::complete to SysengUC15Verification::VerifyToolAndWorkflowCheckBeforeEffect;
    dependency from UC15AttemptLifecycle::blockAttempt to SysengUC15Verification::VerifyBypassBlockedAndExplained,
        SysengUC15Verification::VerifyUnavailableWorkflowOrToolBlocksOperation;
    dependency from UC15AttemptLifecycle to SysengUC15Verification::VerifyRetryUsesCurrentEnforcementConditions;
}
