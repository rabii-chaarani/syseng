package SysengUC01Lifecycle {
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01Orchestration::UC01DesignRequest;
    private import SysengUC01Orchestration::UC01DesignResult;
    private import SysengUC01Workflow::DesignNewSystemWorkflow;

    abstract state def UC01SubmissionEvaluation {
        doc /* Accept one design request, run the approved workflow and retain its result. */
        ref item currentRequest : UC01DesignRequest[0..1];
        ref item latestResult : UC01DesignResult[0..1];

        entry; then awaitingSubmission;
        state awaitingSubmission;
        state evaluating {
            entry action evaluate {
                first start;
                then action run : DesignNewSystemWorkflow {
                    in item :>> request = currentRequest;
                }
                then action recordResult {
                    assign latestResult := run.designResult;
                }
                then done;
            }
        }
        transition submit first awaitingSubmission
            accept request : UC01DesignRequest
            do action { assign currentRequest := request; }
            then evaluating;
    }

    state def UC01WorkflowLifecycle :> UC01SubmissionEvaluation {
        doc /*
         * One instance evaluates one UC01 workflow invocation. The request includes
         * the ordered evidence for successive reviews, corrections and authorized
         * reopenings. The first submission dispatched starts the action. Later
         * submissions have no enabled transition and cannot start another evaluation,
         * including submissions queued at the same time. The result retains the
         * outcome, reason, stage evidence and final evidence for the caller.
         *
         * An invocation that returns a question, retry, timeout or halt closes with
         * that outcome. Further work is a separate invocation. Recovering an ongoing
         * project requires current, authoritative evidence for the last committed
         * revisions and approvals before constructing another request.
         */
        state inputRequired {
            doc /* The result carries the outstanding input or decision. */
        }
        state reworkRequired {
            doc /* The result carries the correction or authorized reopening. */
        }
        state validationTimedOut;
        state halted {
            doc /* The result retains the blocked, rejected, failed or unavailable outcome and reason. */
        }
        state completed;

        transition needInput first evaluating
            if latestResult.outcome == UC01Outcome::question
            then inputRequired;
        transition needRework first evaluating
            if latestResult.outcome == UC01Outcome::retry
            then reworkRequired;
        transition timedOut first evaluating
            if latestResult.outcome == UC01Outcome::timedOut
            then validationTimedOut;
        transition finish first evaluating
            if latestResult.outcome == UC01Outcome::complete
            then completed;
        transition halt first evaluating
            if latestResult.outcome != UC01Outcome::question and
               latestResult.outcome != UC01Outcome::retry and
               latestResult.outcome != UC01Outcome::timedOut and
               latestResult.outcome != UC01Outcome::complete
            then halted;
    }

    dependency from UC01SubmissionEvaluation::submit
        to SysengUC01Verification::VerifyNeedsInterviewStarts;
    dependency from UC01WorkflowLifecycle::needInput
        to SysengUC01Verification::VerifyNeedsInformationCapture,
           SysengUC01Verification::VerifyStageSequence,
           SysengUC01Verification::VerifyResponseToWithheldApproval;
    dependency from UC01WorkflowLifecycle::needRework
        to SysengUC01Verification::VerifyResponseToWithheldApproval,
           SysengUC01Verification::VerifyReassessmentOfDependentStages;
    dependency from UC01WorkflowLifecycle::timedOut
        to SysengUC01Verification::VerifyValidationBeforeApproval,
           SysengUC01Verification::VerifyReassessmentOfDependentStages;
    dependency from UC01WorkflowLifecycle::halt
        to SysengUC01Verification::VerifyValidationBeforeApproval,
           SysengUC01Verification::VerifyApprovalOfTheExactDraft,
           SysengUC01Verification::VerifyAgentEditAuthorisation;
    dependency from UC01WorkflowLifecycle::finish, UC01WorkflowLifecycle::completed
        to SysengUC01Verification::VerifyCompletionConditions,
           SysengUC01Verification::VerifyTheCompleteDesignWorkflow;
}
