package SysengUC01Interface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengDesignTypes::DesignInput;
    private import SysengUC01Capture::UC01NeedsInformation;
    private import SysengUC01Orchestration::UC01DesignResult;
    private import SysengUC08Exercise::ScenarioRequest;

    item def DraftProposal {
        doc /* Proposed content for one stage, relative to the caller's base
               revision. Design Control observes the actual read set and
               obtains authorization before an edit is committed. */
        attribute stageName : String;
        attribute baseRevision : String;
        item files : SourceFile[1..*] ordered;
    }

    item def DesignCall :> AgentCall {
        doc /* Agent's design input for this invocation. Design Control
               builds the approved workflow input from this submission and
               retained project records, including validation and review. */
        item problemInput : DesignInput[0..1];
        item needsInput : UC01NeedsInformation[0..1];
        item draft : DraftProposal[0..1];
        item simulation : ScenarioRequest[0..1];
    }

    item def DesignReply :> WorkflowReply, UC01DesignResult {
        doc /* Returns the established design outcome and review evidence
               from Design Control. A review offer concerns one exact draft. */
    }
}
