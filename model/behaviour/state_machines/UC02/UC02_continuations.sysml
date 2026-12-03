package SysengUC02Continuations {
    private import SysengUC02Dispatch::ContinuePlanning;
    private import SysengUC02Evaluation::PlanningCallEvaluation;

    abstract state def PlanningContinuations :> PlanningCallEvaluation {
        doc /* Every follow-up is evaluated against the retained request, even when
               closed, so the caller can observe refusal. */
        state awaitingCorrection;
        state awaitingRules;
        state awaitingSave;
        state closed;

        transition correctSelections first awaitingCorrection accept followUp : ContinuePlanning
            do action { assign currentCall := followUp; } then evaluating;
        transition retryRules first awaitingRules accept followUp : ContinuePlanning
            do action { assign currentCall := followUp; } then evaluating;
        transition retrySave first awaitingSave accept followUp : ContinuePlanning
            do action { assign currentCall := followUp; } then evaluating;
        transition rejectClosed first closed accept followUp : ContinuePlanning
            do action { assign currentCall := followUp; } then evaluating;
    }
}
