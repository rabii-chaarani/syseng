package SysengUC02SaveCheckpoint {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02StoreReceiptChecks::MatchesPlanningSaveExchange;
    private import SysengUC02TrustedSaveRecovery::*;

    item def PlanningSaveCheckpoint {
        doc /* The current Planning-owned context for the exact original effect.
               The gateway persists it before the write and durably advances the
               queue before acknowledging a new waiting submission. */
        item original : PlanningSaveExchange;
        item context : RecordedPlanningSaveContext;
        attribute checkpointIdentity : String;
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
        ref checkpoint : PlanningSaveCheckpoint = observed.checkpoint;
        return item restoration : RestoreFencedPlanningSave[0..1] =
            if not current.effectUnsettled or not observed.soleOwnerVerified or
                checkpoint.checkpointIdentity == "" or checkpoint.checkpointIdentity != observed.verifiedContextIdentity or
                current.expected.payloadId != observed.verifiedPayloadIdentity or
                not MatchesPlanningSaveExchange(current.expected, checkpoint.original) or
                checkpoint.context.work.pin != current.expected.pinnedRevisionKey or
                checkpoint.context.admission.invocationId != current.expected.exchange.invocationId or
                checkpoint.context.admission.requestIdentity != current.expected.planningRequestId or
                checkpoint.context.admission.authenticatedCaller != current.expected.caller.principalId ? ()
            else new RestoreFencedPlanningSave(context = checkpoint.context, verifiedOriginalEffect = true);
    }
}
