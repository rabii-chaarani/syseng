package SysengUC02SaveApplicationReceipt {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02StoreReceiptChecks::MatchesPlanningSaveExchange;
    private import SysengUC02SaveCheckpoint::PlanningSaveCheckpoint;
    private import SysengUC02TrustedEvents::TrustedPlanningOutcomeObserved;
    private import SysengUC02TrustedSettlement::PlanningEffectObservation;
    private import SysengUC02TrustedRetryQueue::*;

    item def PlanningSaveApplicationReceipt {
        doc /* The owner acknowledges durable application of its exact original
               effect and all dispositions of acknowledged waiting submissions. */
        item original : PlanningSaveExchange;
        attribute storeReceiptId : String;
        attribute checkpointIdentity : String;
        attribute acceptedStateIdentity : String;
        attribute queueDispositionIdentity : String;
        item pendingRetries : TrustedPlanningRetryRequest[*] ordered;
        item refusedRetries : TrustedQueuedPlanningRefusal[*] ordered;
    }

    calc def MayReleasePlanningSaveFence {
        doc /* Release only after independently attributable durable application
               of the same settled proof to the rightful owner. Verify the
               accepted state and queue dispositions from the same transaction.
               The gateway tests this predicate in the atomic fence update
               that arbitrates against queue admission and checkpoint advance. */
        in item current : PlanningSaveEffectState;
        in item checkpoint : PlanningSaveCheckpoint;
        in item applied : PlanningSaveApplicationReceipt[0..1];
        in item settledOutcome : TrustedPlanningOutcomeObserved[0..1];
        in attribute observedCheckpointIdentity : String[0..1];
        in attribute observedAcceptedIdentity : String[0..1];
        in attribute observedQueueDisposition : String[0..1];
        return attribute release : Boolean =
            if applied->isEmpty() or settledOutcome->isEmpty() or current.retainedResult->isEmpty() or
                observedCheckpointIdentity->isEmpty() or observedAcceptedIdentity->isEmpty() or
                observedQueueDisposition->isEmpty() ? false
            else current.effectUnsettled and not current.storeExchangeOutstanding and
                settledOutcome.evidence.boundToAdmittedInvocation and
                settledOutcome.invocationId == current.expected.exchange.invocationId and
                settledOutcome.acceptedStateIdentity == applied.acceptedStateIdentity and
                ((current.retainedResult.disposition == PlanningStoreDisposition::committed and
                  settledOutcome.evidence.observation == PlanningEffectObservation::savedAndReturnedConfirmed) or
                 (current.retainedResult.disposition == PlanningStoreDisposition::notCommitted and
                  settledOutcome.evidence.observation == PlanningEffectObservation::failedSaveConfirmed)) and
                applied.storeReceiptId != "" and applied.storeReceiptId == current.retainedResult.receiptId and
                checkpoint.checkpointIdentity != "" and checkpoint.checkpointIdentity == observedCheckpointIdentity and
                applied.checkpointIdentity == checkpoint.checkpointIdentity and
                applied.acceptedStateIdentity != "" and applied.acceptedStateIdentity == observedAcceptedIdentity and
                applied.queueDispositionIdentity != "" and applied.queueDispositionIdentity == observedQueueDisposition and
                MatchesPlanningSaveExchange(current.expected, checkpoint.original) and
                MatchesPlanningSaveExchange(current.expected, applied.original) and
                MatchesPlanningSaveExchange(current.expected, current.retainedResult.saved) and
                MatchesPlanningQueueDisposition(checkpoint.queued, current.retainedResult.disposition, applied);
    }

    calc def MatchesPlanningQueueDisposition {
        doc /* Compare all acknowledged submissions and their attributable
               dispositions in order, including the empty-queue case. */
        in item queued : TrustedPlanningRetryRequest[*] ordered;
        in attribute disposition : PlanningStoreDisposition;
        in item applied : PlanningSaveApplicationReceipt;
        return attribute matches : Boolean =
            if queued->isEmpty() ? applied.pendingRetries->isEmpty() and applied.refusedRetries->isEmpty()
            else if disposition == PlanningStoreDisposition::committed ?
                applied.pendingRetries->isEmpty() and applied.refusedRetries->notEmpty() and
                applied.refusedRetries.invocationId == queued.invocationId and
                applied.refusedRetries.requestIdentity == queued.requestIdentity and
                applied.refusedRetries.recipient == queued.authenticatedCaller
            else applied.refusedRetries->isEmpty() and applied.pendingRetries->notEmpty() and
                applied.pendingRetries.invocationId == queued.invocationId and
                applied.pendingRetries.requestIdentity == queued.requestIdentity and
                applied.pendingRetries.authenticatedCaller == queued.authenticatedCaller and
                applied.pendingRetries.boundToOwner == queued.boundToOwner;
    }
}
