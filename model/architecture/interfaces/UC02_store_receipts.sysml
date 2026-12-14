package SysengUC02StoreReceipts {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::*;
    private import SysengPlanningTypes::ImplementationPlan;

    item def PlanningSaveExchange {
        doc /* The gateway's outstanding association for one authorized store
               transaction. The payload ID identifies the exact admitted
               record, ordered candidate and immutable revision pin. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute effectId : String;
        attribute planningRequestId : String;
        attribute payloadId : String;
        attribute pinnedRevisionKey : String[0..1] {
            doc /* Preserve the pin established by the owning request.
                   Retrying a retained candidate never reacquires this value. */
        }
    }

    enum def PlanningStoreDisposition {
        doc /* The store establishes the commit outcome independently
               of reply publication. Lost or contradictory receipts are unresolved. */
        enum committed;
        enum notCommitted;
        enum unresolved;
    }

    item def PlanningStoreResult {
        doc /* The record service reports what it can establish about the
               transaction identified by its echo. Receipt identity is
               assigned by the authoritative store. */
        item saved : PlanningSaveExchange;
        attribute receiptId : String;
        attribute disposition : PlanningStoreDisposition;
        attribute diagnosticBytesBase64 : String[0..1] {
            doc /* Lossless original diagnostic bytes. The gateway decodes
                   this field and verifies UTF-8 before textual projection. */
        }
    }

    item def PlanningSaveRead {
        doc /* Read-only lookup of the original effect's authoritative result.
               Use a distinct outstanding exchange from the retired write. */
        item exchange : EvidenceExchange;
        item original : PlanningSaveExchange;
    }

    item def PlanningDiagnosticVerification {
        doc /* The trusted gateway makes this observation from the original
               store receipt bytes after independently attributing the response.
               Verify UTF-8 before replacement, require a graphic non-space
               character, and preserve the complete original detail. */
        attribute receiptId : String;
        attribute originalDetail : String;
        attribute originalBytesBase64 : String;
        attribute validOriginalUTF8 : Boolean;
        attribute hasReportableContent : Boolean;
    }

    item def PlanningReplyPublicationEvidence {
        doc /* The trusted publication boundary verifies that the same
               ordered candidate and request ID reached the admitted caller. An issued
               publish request by itself proves no delivery. */
        item saved : PlanningSaveExchange;
        attribute storeReceiptId : String;
        attribute acceptedStateIdentity : String;
        attribute deliveredToAdmittedCaller : Boolean;
        attribute deliveredRequestId : String;
        item deliveredPlan : ImplementationPlan[0..1];
    }

    enum def PlanningSaveEvidenceDisposition {
        doc /* Distinguish established failure, accepted closure, and
               every outcome that still prohibits a new save. */
        enum unresolved;
        enum failedSaveConfirmed;
        enum savedAndReturnedConfirmed;
    }

    item def PlanningSettlementProof {
        doc /* The trusted gateway's matched settlement evidence for the
               existing owner. The owner correlates these proofs with its
               retained typed candidate and accepted request state. */
        item saved : PlanningSaveExchange;
        item diagnostic : PlanningDiagnosticVerification[0..1];
        item publication : PlanningReplyPublicationEvidence[0..1];
    }

    item def PlanningSaveEffectState {
        doc /* Gateway-owned per-request state spanning store dispatch,
               independent result recording, and later publication. Persist
               unresolved effects and retained receipt identity across restart. */
        item expected : PlanningSaveExchange;
        attribute storeExchangeOutstanding : Boolean;
        attribute effectUnsettled : Boolean;
        item retainedResult : PlanningStoreResult[0..1];
    }
}
