package SysengUC08ScenarioEvidence {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::EvidenceExchange;

    item def ScenarioModelResolutionCall {
        doc /* An admitted exercise model key sent to ModelAdapter under the
               authenticated caller's project and active invocation. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute modelKey : String;
    }

    enum def ScenarioPreparationOutcome {
        doc /* Successful preparation or the first blocking preflight check. */
        enum ready;
        enum unreadableModel;
        enum unresolvedScenario;
        enum missingInput;
        enum missingStartBehaviour;
    }

    item def ScenarioPreparation {
        doc /* The first applicable preflight blocker or a binding to the
               prepared scenario and validated inputs for this invocation.
               Missing-input and missing-start-behaviour results preserve
               the canonical scenario identity established by preflight. */
        attribute outcome : ScenarioPreparationOutcome;
        attribute reason : String[0..1];
        attribute resolvedScenario : String[0..1];
        attribute preparedBindingId : String[0..1];
    }

    enum def ScenarioExecutionStatus {
        doc /* Terminal native evidence for the authorized scenario.
               Completion and interruption both establish a start. */
        enum notStarted;
        enum completed;
        enum interrupted;
        enum unestablished;
    }
}
