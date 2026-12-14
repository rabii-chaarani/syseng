package SysengUC01InitialScheduleRecovery {
    private import SysengUC01InitialScheduleEvaluation::FirstNeedsScheduleEvaluation;
    private import SysengUC01InitialScheduleRecoveryObservations::*;
    private import SysengUC01InitialScheduleRecoveryCorrelation::*;

    abstract state def FirstNeedsScheduleRecovery :> FirstNeedsScheduleEvaluation {
        doc /* Recovery observes one freshly authorized read of the original
               durable effect. It cannot reopen or retry the writer. */
        ref item inquiry : RecheckFirstNeedsSettlement[0..1];
        attribute recoveryStatus : FirstNeedsRecoveryStatus = FirstNeedsRecoveryStatus::unresolved;
        state awaitingReadback;
        state awaitingSettlement;
        state firstNeedsAvailable;
        state closed;
        state verifyingRecovery {
            entry action lookup {
                first start;
                then action observe : ObserveFirstNeedsRecovery {
                    in item :>> request = inquiry;
                }
                then action retain {
                    assign recoveryStatus := FirstNeedsRecoveryStatus::unresolved;
                    if MatchesFirstNeedsRecoveryRead(inquiry, retainedKey, observe.resolvedKey, observe.expectedRead, observe.observed) {
                        assign retainedKey := observe.resolvedKey;
                        assign recoveryStatus := FirstNeedsRecoveredStatus(observe.resolvedKey, observe.observed, confirmedVersion);
                        if recoveryStatus == FirstNeedsRecoveryStatus::committed or
                           recoveryStatus == FirstNeedsRecoveryStatus::current {
                            assign confirmedVersion := observe.observed.original.committedDesignVersion;
                        }
                    }
                } then done;
            }
        }

        transition retryCurrentRead first awaitingReadback accept update : RecheckFirstNeedsSettlement
            if MatchesFirstNeedsRecoveryReceiver(update, request.interview.caller, originalEffectReference)
            do action { assign inquiry := update; }
            then verifyingRecovery;
        transition retrySettlementRead first awaitingSettlement accept update : RecheckFirstNeedsSettlement
            if MatchesFirstNeedsRecoveryReceiver(update, request.interview.caller, originalEffectReference)
            do action { assign inquiry := update; }
            then verifyingRecovery;
    }
}
