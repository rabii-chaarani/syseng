package SysengUC07VerificationExecutionComparison {
    private import ScalarValues::Boolean;
    private import SysengUC07VerificationExamples::ReplyObservation;
    private import SysengVerificationExecution::SameIdentifiers;

    calc def RepliesMatch {
        doc /* Compare named observations with the independent typed expectation. */
        in item actual : ReplyObservation;
        in item expected : ReplyObservation;
        return attribute matches : Boolean =
            actual.hasReview == expected.hasReview
            and SameIdentifiers(actual.architecture, expected.architecture)
            and SameIdentifiers(actual.interfaces, expected.interfaces)
            and SameIdentifiers(actual.needs, expected.needs)
            and SameIdentifiers(actual.requirements, expected.requirements)
            and SameIdentifiers(actual.constraints, expected.constraints)
            and SameIdentifiers(actual.establishedLinks, expected.establishedLinks)
            and SameIdentifiers(actual.reason, expected.reason)
            and SameIdentifiers(actual.designGaps, expected.designGaps)
            and SameIdentifiers(actual.linkGaps, expected.linkGaps);
    }
}
