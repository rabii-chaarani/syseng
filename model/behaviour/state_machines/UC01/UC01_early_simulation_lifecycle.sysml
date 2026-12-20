package SysengUC01EarlySimulationLifecycle {
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01EarlySimulationEvaluation::UC01EarlyEvaluation;
    private import SysengUC01Verification::VerifySimulationTiming;

    state def UC01EarlyInvocation :> UC01EarlyEvaluation {
        doc /* One instance handles one early invocation against the retained design.
               Its current revision and scenario can be eligible before full assembly.
               Every returned outcome closes the invocation. A late observation
               cannot change its record. A retry requires a fresh explicit operation
               with a new Syseng-assigned identity and current evidence.

               The early record is independent of the scheduled design and
               final-validation records. An early invocation does not advance the
               design, reopen it or replace its approvals or recovery evidence. */
        state evidenceAccepted;
        state startRefused {
            doc /* The outcome distinguishes rejected intent from blocked admission. */
        }
        state failed;
        state timedOut;
        state unavailable;

        transition acceptEvidence first evaluating if outcome == UC01Outcome::accepted then evidenceAccepted;
        transition refuseStart first evaluating
            if outcome == UC01Outcome::rejected or outcome == UC01Outcome::blocked
            then startRefused;
        transition failRun first evaluating if outcome == UC01Outcome::failed then failed;
        transition timeOutRun first evaluating if outcome == UC01Outcome::timedOut then timedOut;
        transition evidenceUnavailable first evaluating if outcome == UC01Outcome::unavailable then unavailable;
    }

    dependency earlyInvocationTiming from UC01EarlyInvocation to VerifySimulationTiming;
}
