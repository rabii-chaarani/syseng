package SysengUC01Interface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengDesignTypes::DesignInput;
    private import SysengUC01Capture::UC01NeedsInformation;
    private import SysengUC01Orchestration::UC01DesignResult;
    private import SysengUC08Exercise::ScenarioRequest;

    item def DraftProposal {
        doc /* Proposed content for one stage, relative to the caller's base
               revision. A governed edit requires an authorized working
               model change. For standalone design submit the frozen opening
               interview and ordered SysML files. Use new for the first
               baseRevision, then the current revision ID. A baseRevision
               of review: followed by the current ID requests a fresh human
               review of the same pending bytes. An exact retry reads status.
               The trusted deployment selects the mode. */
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

    item def StandaloneDesignStatus {
        doc /* Read-only view for the authenticated project and interview.
               The revision identifies a saved attempt. The fingerprint
               binds ordered files and earlier approved input revisions.
               No offer secret or approval capability is exposed. */
        attribute designId : String;
        attribute revision : String;
        attribute stageName : String;
        attribute fingerprint : String;
        attribute status : String;
        attribute nextStage : String;
        attribute findings : String[0..*] ordered;
    }

    item def DesignReply :> WorkflowReply, UC01DesignResult {
        doc /* Returns the established design outcome and review evidence
               from Design Control. A review offer concerns one exact draft.
               Repeating the opening interview without a proposal reads
               current status. Only the independent engineer review channel
               can decide a current validated offer. */
        item standalone : StandaloneDesignStatus[0..1];
    }
}
