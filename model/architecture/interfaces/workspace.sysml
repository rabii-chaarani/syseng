package SysengWorkspaceInterface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengUC01ReviewInterface::ReviewCommand;
    private import SysengUC01ProjectReview::ReviewPreset;
    private import SysengUC01ProjectReview::DecisionRoute;
    private import SysengUC01Drafts::UC01RevisionBinding;
    private import SysengUC01Drafts::UC01Outcome;

    item def StartExamination :> EngineerCall {
        doc /* Start UC14 with a read-only source selection. The gateway
               resolves the snapshot before Code Evidence examines it.
               Supplied intent remains separate from implementation claims. */
        item repository : SnapshotSelection;
        attribute scope : String;
        attribute intent : String[*] ordered;
    }

    item def ExaminationIntake {
        doc /* A selection by this engineer for the enrolled author. Only
               the agent's matching retained receipt supplies examinationId.
               Supplied intent stays separate from source observations. */
        attribute id : String;
        attribute scope : String;
        attribute intent : String[*] ordered;
        attribute examinationId : String[0..1];
    }

    item def ReadExamination :> EngineerCall {
        doc /* Refresh the current engineer's selection. This call cannot
               initiate an agent operation or change the examined revision. */
        attribute intakeId : String;
    }

    item def ReadWorkspace :> EngineerCall {
        doc /* Open a design created through MCP. The authenticated engineer
               selects the design ID returned by the agent host. The broker
               obtains the authorised project, author and profile from live
               enrollment. Reading never creates a design or a decision. */
        attribute designId : String;
    }

    item def StageDecision {
        doc /* Decision provenance as recorded by the owner. A blocked
               route cannot be recorded as an acceptance. */
        item revision : UC01RevisionBinding;
        attribute policyRevision : String;
        attribute origin : DecisionRoute;
        attribute outcome : UC01Outcome;
    }

    item def WorkspaceStatus :> WorkflowReply {
        doc /* Current project view for both starts and resume. A rejected
               request identifies the blocker without disclosing a different
               project's records. Protected offers use the review port. */
        attribute outcome : UC01Outcome;
        attribute designId : String[0..1];
        attribute stageName : String[0..1];
        item revision : UC01RevisionBinding[0..1];
        attribute findings : String[*] ordered;
        attribute sourceRevision : String[0..1];
        attribute citations : String[*] ordered;
        attribute gaps : String[*] ordered;
        item history : StageDecision[*] ordered;
        item examinationIntake : ExaminationIntake[0..1];
        attribute modelApiJson : String[0..1] {
            doc /* The viewer projection of the OpenSysML API JSON for the
                   exact revision and its approved inputs. The architecture
                   map and ordered actions share this snapshot. Omit the
                   projection when resolution fails and report findings.
                   Recheck enrollment and the current revision before reply.
                   If either changed, withhold the superseded result. */
        }
    }

    item def TraceModel :> EngineerCall {
        doc /* Select a model element in this design's exact revision. */
        attribute designId : String;
        item revision : UC01RevisionBinding;
        attribute elementId : String;
    }

    item def ModelTrace :> WorkflowReply {
        doc /* Preserve model observations separately from revision-bound
               source citations. Use TraceCorrespondences in either direction
               for implemented actions. Unresolved links stay explicit. */
        item revision : UC01RevisionBinding;
        attribute elements : String[*] ordered;
        attribute observations : String[*] ordered;
        attribute sourceRevision : String[0..1];
        attribute citations : String[*] ordered;
        attribute gaps : String[*] ordered;
    }

    item def ReadApprovalPoints :> ReviewCommand {
        doc /* Read the authenticated project's selection. An unconfigured
               project starts with all points requiring human review. */
    }

    item def ApprovalSelection {
        doc /* A preset derives its own points. Custom requires an explicit
               list, which may be empty. Reject unknown and repeated names. */
        attribute preset : ReviewPreset;
        attribute points : String[*] ordered nonunique;
    }

    item def ReplaceApprovalPoints :> ReviewCommand {
        doc /* Only the authenticated engineer may replace current settings.
               A missing or stale revision leaves the previous selection intact. */
        attribute expectedRevision : String;
        item selection : ApprovalSelection;
    }

    item def ApprovalSettings {
        doc /* Authoritative readback including all available points in
               schedule order. Scenario agreement and final validation
               are independently selectable. */
        attribute policyRevision : String;
        attribute availablePoints : String[1..*] ordered;
        item selection : ApprovalSelection;
    }

    dependency workflowChannel from StartExamination, ReadExamination, ReadWorkspace, TraceModel
        to SysengClientPorts::EngineerWorkflowPort;
    dependency reviewChannel from ReadApprovalPoints, ReplaceApprovalPoints
        to SysengUC01ReviewInterface::EngineerReviewPort;
    dependency approvalChecks from ReplaceApprovalPoints to SysengUC01ProjectReview::MaySetApprovals,
        SysengUC01Verification::VerifyStageSequence, SysengUC01Verification::VerifyApprovalOfTheExactDraft;
}
