package SysengUC02PlanningVerificationComparison {
    private import ScalarValues::Boolean;
    private import SysengUC02PlanningVerificationObservations::PlanningObservation;
    private import SysengVerificationExecution::*;

    calc def MatchesPlanningObservation {
        doc /* Compare the complete scoped reply and retained request against the independent expectation. */
        in item actual : PlanningObservation;
        in item expected : PlanningObservation;
        return attribute matches : Boolean =
            actual.requestId == expected.requestId and actual.recipient == expected.recipient
            and actual.outcome == expected.outcome and SameSequence(actual.details, expected.details)
            and actual.retained.recordId == expected.retained.recordId and actual.retained.modelRevision == expected.retained.modelRevision
            and SameIdentifiers(actual.retained.selections, expected.retained.selections) and actual.retained.closed == expected.retained.closed
            and SameIdentifiers(actual.retained.rules, expected.retained.rules)
            and SameSequence(actual.plan.tasks, expected.plan.tasks) and SameSequence(actual.plan.outcomes, expected.plan.outcomes)
            and SameIdentifiers(actual.plan.prerequisites, expected.plan.prerequisites)
            and SameIdentifiers(actual.plan.actions, expected.plan.actions)
            and SameIdentifiers(actual.plan.components, expected.plan.components)
            and SameIdentifiers(actual.plan.interfaces, expected.plan.interfaces)
            and SameIdentifiers(actual.plan.cases, expected.plan.cases);
    }
}
