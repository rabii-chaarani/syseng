package SysengUC02SaveCheckpoint {
    private import ScalarValues::*;
    private import ControlFunctions::exists;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02StoreReceiptChecks::MatchesPlanningSaveExchange;
    private import SysengUC02TrustedSaveRecovery::*;
    private import SysengUC02TrustedRetryQueue::TrustedPlanningRetryRequest;
    private import SysengWorkflowContracts::*;
    private import SysengUC02Interface::ContinuePlanning;

    item def PlanningSaveCheckpoint {
        doc /* The current Planning-owned context for the exact original effect.
               The gateway persists it before the write and durably advances the
               queue before acknowledging a new waiting submission. */
        item original : PlanningSaveExchange;
        attribute ownerContextBase64 : String {
            doc /* Standard padded base64 of the exact versioned Planning
                   context bytes. The original admission variant is explicit. */
        }
        item queued : TrustedPlanningRetryRequest[*] ordered;
        item queuedDispatches : RecordedQueuedPlanningDispatch[*] ordered;
        attribute checkpointIdentity : String;
        attribute previousCheckpointIdentity : String[0..1] {
            doc /* Empty on creation. An append compares against the current
                   durable checkpoint and changes only the ordered queue. */
        }
    }

    item def RecordedQueuedPlanningDispatch {
        doc /* The original authenticated submission, captured before
               acknowledging the matching compact owner queue entry. */
        attribute invocationId : String;
        item caller : AuthenticatedCaller;
        item request : WorkflowCall {
            doc /* The catalog identifies this payload as ContinuePlanning.
                   Verify its concrete type before using the queued call. */
        }
    }

    item def PlanningSaveCheckpointObservation {
        doc /* The gateway attributes the provider, reads the current checkpoint,
               verifies its exact context bytes, recomputes the original ordered
               completed-plan payload identity and claims the sole receiver. */
        item checkpoint : PlanningSaveCheckpoint;
        attribute verifiedContextIdentity : String;
        attribute verifiedPayloadIdentity : String;
        attribute soleOwnerVerified : Boolean;
    }

    calc def RestorePlanningSaveOwner {
        doc /* Restore the exact original effect before sending settlement.
               A store result may already be definitive while the owner fence
               remains unresolved. The same write never runs a second time. */
        in item current : PlanningSaveEffectState;
        in item observed : PlanningSaveCheckpointObservation;
        in item decoded : RecordedPlanningSaveContext;
        ref checkpoint : PlanningSaveCheckpoint = observed.checkpoint;
        return item restoration : RestoreFencedPlanningSave[0..1] =
            if not current.effectUnsettled or not observed.soleOwnerVerified or
                checkpoint.ownerContextBase64 == "" or checkpoint.checkpointIdentity == "" or checkpoint.checkpointIdentity != observed.verifiedContextIdentity or
                current.expected.payloadId != observed.verifiedPayloadIdentity or
                not MatchesPlanningSaveExchange(current.expected, checkpoint.original) or
                decoded.work.pin != current.expected.pinnedRevisionKey or
                decoded.admission.invocationId != current.expected.exchange.invocationId or
                decoded.admission.requestIdentity != current.expected.planningRequestId or
                decoded.admission.authenticatedCaller != current.expected.caller.principalId or
                decoded.queued.invocationId != checkpoint.queued.invocationId or
                decoded.queued.requestIdentity != checkpoint.queued.requestIdentity or
                decoded.queued.authenticatedCaller != checkpoint.queued.authenticatedCaller or
                decoded.queued.boundToOwner != checkpoint.queued.boundToOwner or
                not MatchesRecordedPlanningQueue(checkpoint) ? ()
            else new RestoreFencedPlanningSave(context = decoded, verifiedOriginalEffect = true);
    }

    calc def MatchesRecordedPlanningQueue {
        doc /* Every compact entry has its original scoped dispatch in the
               same arrival order. Independently verify the durable bytes. */
        in item checkpoint : PlanningSaveCheckpoint;
        return attribute matched : Boolean =
            checkpoint.queued.invocationId == checkpoint.queuedDispatches.invocationId and
            checkpoint.queued.authenticatedCaller == checkpoint.queuedDispatches.caller.principalId and
            not checkpoint.queued->exists { in queued : TrustedPlanningRetryRequest;
                queued.requestIdentity != checkpoint.original.planningRequestId or not queued.boundToOwner } and
            not checkpoint.queuedDispatches->exists { in original : RecordedQueuedPlanningDispatch;
                if original.request istype ContinuePlanning ?
                (original.request as ContinuePlanning).requestId != checkpoint.original.planningRequestId or
                original.caller.principalId != checkpoint.original.caller.principalId or
                original.caller.projectId != checkpoint.original.caller.projectId or
                original.caller.role != checkpoint.original.caller.role else true };
    }
}
