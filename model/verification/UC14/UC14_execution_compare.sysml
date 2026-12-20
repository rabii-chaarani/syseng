package SysengUC14VerificationExecutionComparison {
    private import ScalarValues::Boolean;
    private import SysengUC14VerificationExamples::ReplyObservation;
    private import SysengVerificationExecution::SameIdentifiers;
private import SysengVerificationExecution::SameSequence;

    calc def RepliesMatch {
        doc /* Compare named observations with the independent typed expectation. */
        in item actual : ReplyObservation;
        in item expected : ReplyObservation;
        return attribute matches : Boolean =
            actual.hasEvidence == expected.hasEvidence
            and SameIdentifiers(actual.revision, expected.revision)
            and SameIdentifiers(actual.scopeName, expected.scopeName)
            and SameIdentifiers(actual.citations, expected.citations)
            and SameIdentifiers(actual.gaps, expected.gaps)
            and SameIdentifiers(actual.reasons, expected.reasons)
            and actual.receiptCount == expected.receiptCount
            and SameSequence(actual.drafts, expected.drafts)
            and SameSequence(actual.statuses, expected.statuses)
            and SameSequence(actual.findings, expected.findings)
            and SameSequence(actual.blockers, expected.blockers);
    }
}
