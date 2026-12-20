package SysengUC01GovernedDraftLifecycle {
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01GovernedDraftEvaluation::UC01DraftEvaluation;

    state def UC01GovernedDraftLifecycle :> UC01DraftEvaluation {
        doc /* One admitted governed draft invocation from continuing project history.
               It retains its own terminal result and cannot accept a second submission. */
        state inputRequired;
        state reworkRequired;
        state validationTimedOut;
        state halted;
        state completed;

        transition needInput first evaluating
            if latestResult.outcome == UC01Outcome::question then inputRequired;
        transition needRework first evaluating
            if latestResult.outcome == UC01Outcome::retry then reworkRequired;
        transition timedOut first evaluating
            if latestResult.outcome == UC01Outcome::timedOut then validationTimedOut;
        transition finish first evaluating
            if latestResult.outcome == UC01Outcome::complete then completed;
        transition halt first evaluating
            if latestResult.outcome != UC01Outcome::question and
               latestResult.outcome != UC01Outcome::retry and
               latestResult.outcome != UC01Outcome::timedOut and
               latestResult.outcome != UC01Outcome::complete then halted;
    }
}
