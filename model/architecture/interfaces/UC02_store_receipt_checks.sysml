package SysengUC02StoreReceiptChecks {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengUC02StoreReceipts::*;

    calc def MatchesPlanningSaveExchange {
        doc /* Match transport-established authority, both exchange IDs and
               the exact governed effect and retained payload identity. */
        in item expected : PlanningSaveExchange;
        in item observed : PlanningSaveExchange;
        return attribute matches : Boolean =
            expected.exchange.invocationId != "" and expected.exchange.requestId != "" and
            expected.effectId != "" and expected.planningRequestId != "" and expected.payloadId != "" and
            expected.caller.principalId != "" and expected.caller.projectId != "" and
            observed.exchange.invocationId == expected.exchange.invocationId and
            observed.exchange.requestId == expected.exchange.requestId and
            observed.caller.principalId == expected.caller.principalId and
            observed.caller.projectId == expected.caller.projectId and
            observed.caller.role == expected.caller.role and observed.effectId == expected.effectId and
            observed.planningRequestId == expected.planningRequestId and observed.payloadId == expected.payloadId and
            observed.pinnedRevisionKey == expected.pinnedRevisionKey;
    }

    calc def MatchesPlanningPublication {
        doc /* Accept the publication proof of this admitted committed
               payload and store receipt only after delivery was established. */
        in item commit : PlanningStoreResult;
        in item published : PlanningReplyPublicationEvidence[0..1];
        return attribute matches : Boolean =
            if published->isEmpty() ? false else
            MatchesPlanningSaveExchange(commit.saved, published.saved) and
            published.storeReceiptId == commit.receiptId and published.acceptedStateIdentity != "" and
            published.deliveredToAdmittedCaller and published.deliveredPlan->notEmpty();
    }

    calc def AcceptInitialPlanningStoreResult {
        doc /* Consume the authoritative store exchange only once. Keep the
               effect unresolved while publication remains unproved. */
        in item current : PlanningSaveEffectState;
        in item observed : PlanningStoreResult;
        in attribute actualStoreVerified : Boolean;
        return attribute admissible : Boolean =
            actualStoreVerified and current.effectUnsettled and current.storeExchangeOutstanding and
            current.retainedResult->isEmpty() and observed.receiptId != "" and
            MatchesPlanningSaveExchange(current.expected, observed.saved);
    }

    calc def MatchRetainedPlanningStoreResult {
        doc /* Match a receipt reread from the gateway's retained effect
               record, rather than taking another provider response. */
        in item current : PlanningSaveEffectState;
        in item retained : PlanningStoreResult;
        in attribute retainedRecordVerified : Boolean;
        return attribute matches : Boolean =
            retainedRecordVerified and current.effectUnsettled and not current.storeExchangeOutstanding and
            current.retainedResult->notEmpty() and retained.receiptId != "" and
            current.retainedResult.receiptId == retained.receiptId and
            current.retainedResult.disposition == retained.disposition and
            current.retainedResult.diagnosticBytesBase64 == retained.diagnosticBytesBase64 and
            MatchesPlanningSaveExchange(current.expected, current.retainedResult.saved) and
            MatchesPlanningSaveExchange(current.retainedResult.saved, retained.saved);
    }
}
