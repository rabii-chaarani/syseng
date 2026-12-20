package SysengUC01InitialScheduleLifecycle {
    private import SequenceFunctions::*;
    private import SysengUC01InitialScheduleObservations::FirstNeedsSelectionDecision;
    private import SysengUC01InitialScheduleCorrelation::MatchesFirstNeedsPreflight;
    private import SysengUC01InitialScheduleRecoverySettlement::FirstNeedsRecoverySettlement;

    state def FirstNeedsScheduleLifecycle :> FirstNeedsRecoverySettlement {
        doc /* Distinct owned first-use occurrence. Unavailable or failed
               initialization retains no ordinary permission. Established
               ordinary off-profile, existing or custom service stays on
               the original interview route. Recover only using authorized
               reads of the retained original effect. */
        state ordinaryInterview;

        transition ordinary first selected
            if selectedDisposition == FirstNeedsSelectionDecision::ordinary and
               preflight->isEmpty() and originalEffectReference->isEmpty()
            then ordinaryInterview;
        transition restoreUnresolved first selected
            if selectedDisposition == FirstNeedsSelectionDecision::recover and preflight->isEmpty() and
               originalEffectReference->notEmpty() and originalEffectReference != ""
            do action { assign unknownSettlement := true; }
            then awaitingSettlement;
        transition refuseSelection first selected
            if not (selectedDisposition == FirstNeedsSelectionDecision::fresh and originalEffectReference->isEmpty() and
                    MatchesFirstNeedsPreflight(request.interview, preflight)) and
               not (selectedDisposition == FirstNeedsSelectionDecision::ordinary and
                    preflight->isEmpty() and originalEffectReference->isEmpty()) and
               not (selectedDisposition == FirstNeedsSelectionDecision::recover and preflight->isEmpty() and
                    originalEffectReference->notEmpty() and originalEffectReference != "")
            then closed;

        transition ready first evaluating if eligible then firstNeedsAvailable;
        transition seekReadback first evaluating if commitConfirmed and not eligible then awaitingReadback;
        transition seekSettlement first evaluating if unknownSettlement then awaitingSettlement;
        transition closeWithoutCommit first evaluating
            if not commitConfirmed and not unknownSettlement then closed;
    }

    dependency firstNeedsContinuation from FirstNeedsScheduleLifecycle
        to SysengUC01Lifecycle::UC01WorkflowLifecycle, SysengUC01GovernedDraftLifecycle::UC01GovernedDraftLifecycle;
}
