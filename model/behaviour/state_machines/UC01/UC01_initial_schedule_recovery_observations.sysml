package SysengUC01InitialScheduleRecoveryObservations {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsEffectKey;
    private import SysengUC01InitialScheduleReadback::*;

    item def RecheckFirstNeedsSettlement {
        doc /* Internal handoff for a fresh authenticated read. The Gateway
               issues this private reference from retained original authority,
               including when its writer response was lost. Caller inputs do
               not supply the reference or establish authority. */
        item caller : AuthenticatedCaller;
        item exchange : EvidenceExchange;
        attribute originalEffectReference : String;
    }

    enum def FirstNeedsRecoveryStatus {
        doc /* Status derived from exact original settlement and current readback. */
        enum unresolved;
        enum committed;
        enum current;
        enum noCommit;
    }

    action def ObserveFirstNeedsRecovery {
        doc /* Authorize the current read invocation and resolve the exact
               originally retained key in the protected Gateway. This
               independent lookup never permits the writer. An unavailable,
               stale or contradictory result supplies no authority. */
        in item request : RecheckFirstNeedsSettlement;
        out item resolvedKey : UC01FirstNeedsEffectKey[0..1];
        out item expectedRead : UC01FirstNeedsRead[0..1];
        out item observed : UC01FirstNeedsReadback[0..1];
    }
}
