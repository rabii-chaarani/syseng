package SysengUC02SaveReconciliation {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengRecordsInterface::PlanningSaveReadReceipt;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02StoreReceiptChecks::*;

    calc def ReconcilePlanningStoreResult {
        doc /* Match the trusted outstanding read and exact original effect.
               Atomically retain its definitive receipt in the vacant slot.
               The gateway consumes the read separately and never reopens
               the write exchange or settles the owner event here. */
        in item current : PlanningSaveEffectState;
        in item outstanding : PlanningSaveRead[0..1];
        in item observed : PlanningSaveReadReceipt[0..1];
        in attribute actualStoreVerified : Boolean;
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        attribute matched : Boolean =
            if not actualStoreVerified or outstanding->isEmpty() or observed->isEmpty() or
                observed.originalReceipt->isEmpty() ? false
            else if not SettledPlanningStoreReceipt(observed.originalReceipt, diagnostic) ? false
            else outstanding.exchange.invocationId != "" and outstanding.exchange.requestId != "" and
                (outstanding.exchange.invocationId != current.expected.exchange.invocationId or
                    outstanding.exchange.requestId != current.expected.exchange.requestId) and
                observed.query.exchange.invocationId == outstanding.exchange.invocationId and
                observed.query.exchange.requestId == outstanding.exchange.requestId and
                MatchesPlanningSaveExchange(current.expected, outstanding.original) and
                MatchesPlanningSaveExchange(outstanding.original, observed.query.original) and
                MatchesPlanningSaveExchange(outstanding.original, observed.originalReceipt.planningResult.saved);
        return item nextState : PlanningSaveEffectState =
            if current.effectUnsettled and not current.storeExchangeOutstanding and current.retainedResult->isEmpty() and matched ?
                new PlanningSaveEffectState(expected = current.expected, storeExchangeOutstanding = false,
                    effectUnsettled = true, retainedResult = observed.originalReceipt.planningResult)
            else current;
    }
}
