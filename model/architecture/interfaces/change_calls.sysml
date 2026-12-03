package SysengChangeInterfaces {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengUC11Reply::SelectionReply;
    private import SysengUC12Assessment::ImpactReport;
    private import SysengUC13Evidence::EditIntent;
    private import SysengUC13Lifecycle::EditTargetReply;

    item def SelectTests :> AgentCall {
        doc /* Identifies changed paths, including removed paths, and the
               repository snapshot for the change. */
        item repository : SnapshotSelection;
        attribute changedPaths : String[*];
    }

    item def TestSelectionReply :> WorkflowReply, SelectionReply {
        doc /* Returns separate update and run selections, with evidence
               gaps and established empty selections retained independently. */
    }

    item def AssessChangeImpact :> AgentCall {
        doc /* Identifies the proposed or completed change and the snapshot
               in scope. The provider establishes current evidence and relations. */
        item repository : SnapshotSelection;
        attribute targets : String[*];
        attribute change : String[0..1];
    }

    item def ChangeImpactReply :> WorkflowReply, ImpactReport {
        doc /* Reports supported direct and downstream impacts and gaps. */
    }

    item def LocateEditTargets :> AgentCall {
        doc /* Identifies edit intent and the repository snapshot before
               the agent opens source. */
        item repository : SnapshotSelection;
        item intent : EditIntent;
    }

    item def EditLocationReply :> WorkflowReply, EditTargetReply {
        doc /* Returns qualified target locations and relevance, with
               unresolved roles for an incomplete result. Opening a location
               requires the applicable authorized route. */
    }
}
