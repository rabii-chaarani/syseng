package SysengUC01InitialScheduleRecoverySettlement {
    private import SysengUC01InitialScheduleRecovery::FirstNeedsScheduleRecovery;
    private import SysengUC01InitialScheduleRecoveryObservations::FirstNeedsRecoveryStatus;

    abstract state def FirstNeedsRecoverySettlement :> FirstNeedsScheduleRecovery {
        doc /* A confirmed commit survives a missing or contradictory current
               read. An unresolved result never authorizes new writer entry. */
        transition recoveredCurrent first verifyingRecovery
            if recoveryStatus == FirstNeedsRecoveryStatus::current
            do action { assign commitConfirmed := true; assign unknownSettlement := false; assign eligible := true; }
            then firstNeedsAvailable;
        transition recoveredCommit first verifyingRecovery
            if recoveryStatus == FirstNeedsRecoveryStatus::committed
            do action { assign commitConfirmed := true; assign unknownSettlement := false; }
            then awaitingReadback;
        transition recoveredNoCommit first verifyingRecovery
            if recoveryStatus == FirstNeedsRecoveryStatus::noCommit and not commitConfirmed
            do action { assign unknownSettlement := false; }
            then closed;
        transition keepKnownCommit first verifyingRecovery
            if commitConfirmed and (recoveryStatus == FirstNeedsRecoveryStatus::unresolved or
                recoveryStatus == FirstNeedsRecoveryStatus::noCommit)
            then awaitingReadback;
        transition keepUnresolved first verifyingRecovery
            if not commitConfirmed and recoveryStatus == FirstNeedsRecoveryStatus::unresolved
            then awaitingSettlement;
    }
}
