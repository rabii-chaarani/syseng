package SysengUC02Attempt {
    private import ScalarValues::*;
    private import SysengPlanningTypes::*;

    enum def CallRoute {
        doc /* Work outstanding for a planning call. */
        enum fresh;
        enum correction;
        enum ruleRetry;
        enum saveRetry;
        enum refused;
    }

    item def RequestEvidence :> PlanningRecord {
        doc /* Resolved inputs retained with the candidate for a save retry. */
        item rulesUsed : ResolvedPlanningRule[*];
    }

    item def PlanningRevision {
        doc /* Resolution results for one repository revision. Task descriptions
               use stable model identity order. Declared links include identified
               shared-interface prerequisites. Code links are optional. */
        attribute revisionKey : String;
        attribute scenarioNames : String[*];
        item declaredLinks : PrerequisiteLink[*];
        attribute indeterminateOrderFor : String[*];
        item tasksByIdentity : ImplementationTask[*] ordered;
    }

    item def PlanningAttempt {
        doc /* Observations of the repository, retained record and storage operation
               for this call. Resolution observations refer to the request revision,
               selected scenarios and current engineer configuration. */
        attribute allocatedId : String;
        item record : RequestEvidence[0..1];
        attribute pending : CallRoute;
        item revisions : PlanningRevision[*];
        item configuredRules : ConfiguredPlanningRule[*];
        item resolvedRules : ResolvedPlanningRule[*];
        attribute ruleBlocker : String[0..1];
        attribute saveSucceeded : Boolean;
        attribute saveBlocker : String[0..1];
    }
}
