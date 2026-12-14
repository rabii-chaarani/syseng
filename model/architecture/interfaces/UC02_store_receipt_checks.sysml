package SysengUC02StoreReceiptChecks {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengRecordsInterface::StoreReceipt;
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
            published.deliveredToAdmittedCaller and published.deliveredRequestId == commit.saved.planningRequestId and
            published.deliveredPlan->notEmpty();
    }

    calc def SettledPlanningStoreReceipt {
        doc /* Only a coherent authoritative store outcome may occupy the
               immutable receipt slot. Proof of retry or delivery is separate. */
        in item receipt : StoreReceipt;
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        return attribute settled : Boolean =
            if receipt.planningResult->isEmpty() or receipt.planningResult.receiptId == "" ? false
            else if receipt.committed ?
                receipt.planningResult.disposition == PlanningStoreDisposition::committed and
                receipt.blocker->isEmpty() and receipt.planningResult.diagnosticBytesBase64->isEmpty()
            else receipt.planningResult.disposition == PlanningStoreDisposition::notCommitted and
                VerifiedOriginalPlanningDiagnostic(receipt, diagnostic);
    }

    calc def RetirePlanningStoreExchange {
        doc /* A matched response or independently established exchange expiry
               retires the write exchange. Only a matched, settled response
               may fill the receipt slot. The effect fence stays in force. */
        in item current : PlanningSaveEffectState;
        in item receipt : StoreReceipt[0..1];
        in attribute actualStoreVerified : Boolean;
        in attribute exchangeExpired : Boolean;
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        attribute matched : Boolean =
            if not actualStoreVerified or receipt->isEmpty() or receipt.planningResult->isEmpty() ? false
            else MatchesPlanningSaveExchange(current.expected, receipt.planningResult.saved);
        return item nextState : PlanningSaveEffectState =
            if current.effectUnsettled and current.storeExchangeOutstanding and current.retainedResult->isEmpty() and
                (matched or exchangeExpired) ?
                new PlanningSaveEffectState(expected = current.expected, storeExchangeOutstanding = false,
                    effectUnsettled = true,
                    retainedResult = if matched and SettledPlanningStoreReceipt(receipt, diagnostic) ? receipt.planningResult else ())
            else current;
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
            retained.disposition != PlanningStoreDisposition::unresolved and
            current.retainedResult.receiptId == retained.receiptId and
            current.retainedResult.disposition == retained.disposition and
            current.retainedResult.diagnosticBytesBase64 == retained.diagnosticBytesBase64 and
            MatchesPlanningSaveExchange(current.expected, current.retainedResult.saved) and
            MatchesPlanningSaveExchange(current.retainedResult.saved, retained.saved);
    }

    calc def VerifiedOriginalPlanningDiagnostic {
        doc /* Accept only the original detail verified by the trusted
               gateway for the exact nonempty authoritative receipt. */
        in item receipt : StoreReceipt;
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        return attribute matches : Boolean =
            if diagnostic->isEmpty() or receipt.blocker->isEmpty() or receipt.planningResult->isEmpty() ? false else
            diagnostic.receiptId == receipt.planningResult.receiptId and
            receipt.planningResult.diagnosticBytesBase64->notEmpty() and diagnostic.originalBytesBase64 != "" and
            diagnostic.originalBytesBase64 == receipt.planningResult.diagnosticBytesBase64 and diagnostic.validOriginalUTF8 and diagnostic.hasReportableContent and
            diagnostic.originalDetail != "" and diagnostic.originalDetail == receipt.blocker;
    }
}
