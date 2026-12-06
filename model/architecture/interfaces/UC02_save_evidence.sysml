package SysengUC02SaveEvidence {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengRecordsInterface::StoreReceipt;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02StoreReceiptChecks::*;

    calc def VerifiedPlanningSaveDisposition {
        doc /* Classify a matched authoritative receipt consumed once by the
               existing gateway. Match any later publication while the
               same effect remains unresolved. A missing proof leaves
               retry and accepted closure blocked. */
        in item expected : PlanningSaveExchange;
        in item receipt : StoreReceipt[0..1];
        in attribute authorityVerified : Boolean;
        in attribute effectUnsettled : Boolean;
        in item diagnostic : PlanningDiagnosticVerification[0..1];
        in item published : PlanningReplyPublicationEvidence[0..1];
        return attribute disposition : PlanningSaveEvidenceDisposition =
            if not authorityVerified or not effectUnsettled or receipt->isEmpty() ?
                PlanningSaveEvidenceDisposition::unresolved
            else if receipt.planningResult->isEmpty() or receipt.planningResult.receiptId == "" or
                    not MatchesPlanningSaveExchange(expected, receipt.planningResult.saved) ?
                PlanningSaveEvidenceDisposition::unresolved
            else if receipt.committed and receipt.blocker->isEmpty() and
                    receipt.planningResult.disposition == PlanningStoreDisposition::committed and
                    receipt.planningResult.diagnosticBytesBase64->isEmpty() and MatchesPlanningPublication(receipt.planningResult, published) ?
                PlanningSaveEvidenceDisposition::savedAndReturnedConfirmed
            else if not receipt.committed and receipt.planningResult.disposition == PlanningStoreDisposition::notCommitted and
                    published->isEmpty() and VerifiedOriginalPlanningDiagnostic(receipt, diagnostic) ?
                PlanningSaveEvidenceDisposition::failedSaveConfirmed
            else PlanningSaveEvidenceDisposition::unresolved;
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
