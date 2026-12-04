package SysengUC11VerificationExecutionComparison {
    private import ScalarValues::Boolean;
    private import SysengUC11VerificationExamples::ReplyObservation;
    private import SysengVerificationExecution::SameIdentifiers;

    calc def RepliesMatch {
        doc /* Compare named observations with the independent typed expectation. */
        in item actual : ReplyObservation;
        in item expected : ReplyObservation;
        return attribute matches : Boolean =
            SameIdentifiers(actual.updateIds, expected.updateIds)
            and SameIdentifiers(actual.runIds, expected.runIds)
            and SameIdentifiers(actual.updates, expected.updates)
            and SameIdentifiers(actual.runs, expected.runs)
            and SameIdentifiers(actual.unresolved, expected.unresolved)
            and SameIdentifiers(actual.updateGaps, expected.updateGaps)
            and SameIdentifiers(actual.runGaps, expected.runGaps)
            and SameIdentifiers(actual.emptyUpdates, expected.emptyUpdates)
            and SameIdentifiers(actual.emptyRuns, expected.emptyRuns)
            and actual.partialUpdates == expected.partialUpdates
            and actual.partialRuns == expected.partialRuns;
    }
}
