package SysengUC03VerificationExecutionComparison {
    private import ScalarValues::Boolean;
    private import SysengUC03VerificationExamples::ReplyObservation;
    private import SysengVerificationExecution::SameIdentifiers;

    calc def RepliesMatch {
        doc /* Compare named observations with the independent typed expectation. */
        in item actual : ReplyObservation;
        in item expected : ReplyObservation;
        return attribute matches : Boolean =
            actual.hasStructure == expected.hasStructure
            and actual.hasFailure == expected.hasFailure
            and SameIdentifiers(actual.why, expected.why)
            and SameIdentifiers(actual.selection, expected.selection)
            and SameIdentifiers(actual.categories, expected.categories)
            and actual.correctUse == expected.correctUse
            and SameIdentifiers(actual.folders, expected.folders)
            and SameIdentifiers(actual.modules, expected.modules)
            and SameIdentifiers(actual.internalParts, expected.internalParts)
            and SameIdentifiers(actual.interfaces, expected.interfaces)
            and SameIdentifiers(actual.dependencies, expected.dependencies);
    }
}
