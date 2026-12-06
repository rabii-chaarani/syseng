package SysengUC02SaveApplicationReceipt {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02StoreReceiptChecks::MatchesPlanningSaveExchange;
    private import SysengUC02SaveCheckpoint::PlanningSaveCheckpoint;
    private import SysengUC02TrustedEvents::TrustedPlanningOutcomeObserved;
    private import SysengUC02TrustedSettlement::PlanningEffectObservation;

    item def PlanningSaveApplicationReceipt {
        doc /* The owner acknowledges durable application of its exact original
               effect and all dispositions of acknowledged waiting submissions. */
        item original : PlanningSaveExchange;
        attribute storeReceiptId : String;
        attribute checkpointIdentity : String;
        attribute acceptedStateIdentity : String;
        attribute queueDispositionIdentity : String;
    }

    calc def MayReleasePlanningSaveFence {
        doc /* Release only after independently attributable durable application
               of the same settled proof to the rightful owner. Verify the
               accepted state and queue dispositions from the same transaction. */
        in item current : PlanningSaveEffectState;
        in item checkpoint : PlanningSaveCheckpoint;
        in item applied : PlanningSaveApplicationReceipt[0..1];
        in item settledOutcome : TrustedPlanningOutcomeObserved[0..1];
        in attribute observedAcceptedIdentity : String[0..1];
        in attribute observedQueueDisposition : String[0..1];
        return attribute release : Boolean =
            if applied->isEmpty() or settledOutcome->isEmpty() or current.retainedResult->isEmpty() or
                observedAcceptedIdentity->isEmpty() or observedQueueDisposition->isEmpty() ? false
            else current.effectUnsettled and not current.storeExchangeOutstanding and
                settledOutcome.evidence.boundToAdmittedInvocation and
                settledOutcome.invocationId == current.expected.exchange.invocationId and
                settledOutcome.acceptedStateIdentity == applied.acceptedStateIdentity and
                ((current.retainedResult.disposition == PlanningStoreDisposition::committed and
                  settledOutcome.evidence.observation == PlanningEffectObservation::savedAndReturnedConfirmed) or
                 (current.retainedResult.disposition == PlanningStoreDisposition::notCommitted and
                  settledOutcome.evidence.observation == PlanningEffectObservation::failedSaveConfirmed)) and
                applied.storeReceiptId != "" and applied.storeReceiptId == current.retainedResult.receiptId and
                checkpoint.checkpointIdentity != "" and applied.checkpointIdentity == checkpoint.checkpointIdentity and
                applied.acceptedStateIdentity != "" and applied.acceptedStateIdentity == observedAcceptedIdentity and
                applied.queueDispositionIdentity != "" and applied.queueDispositionIdentity == observedQueueDisposition and
                MatchesPlanningSaveExchange(current.expected, checkpoint.original) and
                MatchesPlanningSaveExchange(current.expected, applied.original) and
                MatchesPlanningSaveExchange(current.expected, current.retainedResult.saved);
    }
}
