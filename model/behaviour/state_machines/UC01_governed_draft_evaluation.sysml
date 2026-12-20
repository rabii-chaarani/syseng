package SysengUC01GovernedDraftEvaluation {
    private import SysengUC01Orchestration::UC01DesignResult;
    private import SysengUC01GovernedDraftPreparation::RunGovernedDraftContinuation;
    private import SysengUC01GovernedDraftObservations::UC01GovernedDraftInvocation;

    abstract state def UC01DraftEvaluation {
        doc /* Evaluate the exact submitted continuation once within this occurrence. */
        ref item currentRequest : UC01GovernedDraftInvocation[0..1];
        ref item latestResult : UC01DesignResult[0..1];

        entry; then awaitingSubmission;
        state awaitingSubmission;
        state evaluating {
            entry action evaluate {
                first start;
                then action run : RunGovernedDraftContinuation {
                    in item :>> invocation = currentRequest;
                }
                then action retainResult {
                    assign latestResult := new UC01DesignResult(
                        outcome = run.outcome, reason = run.reason,
                        stageEvidence = run.stageEvidence, finalEvidence = ());
                }
                then done;
            }
        }

        transition submit first awaitingSubmission
            accept request : UC01GovernedDraftInvocation
            do action { assign currentRequest := request; }
            then evaluating;
    }
}
