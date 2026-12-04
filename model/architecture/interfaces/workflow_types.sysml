package SysengWorkflowContracts {
    private import ScalarValues::String;

    abstract item def WorkflowCall {
        doc /* A caller-owned submission. The authenticated route identifies
               the caller and project independently of the submission. */
    }

    abstract item def AgentCall :> WorkflowCall {
        doc /* A workflow operation exposed through the agent MCP channel. */
    }

    abstract item def EngineerCall :> WorkflowCall {
        doc /* A workflow operation exposed through the authenticated engineer channel. */
    }

    abstract item def WorkflowReply {
        doc /* A modeled outcome. Protocol and tool execution failures use
               the error reporting of the channel carrying the call. */
    }

    item def SnapshotSelection {
        doc /* Caller selection of a commit or immutable snapshot. The
               provider verifies it against the authorized project scope. */
        attribute snapshotKey : String;
    }

    item def ModelSelection :> SnapshotSelection {
        doc /* A SysML entry selected within the specified snapshot. */
        attribute modelEntry : String;
    }

    item def SourceFile {
        doc /* Project-relative file location and its exact text contents. */
        attribute path : String;
        attribute contents : String;
    }

    item def EvidenceScope {
        doc /* Project and immutable version bound by a trusted resolver. */
        attribute projectId : String;
        attribute snapshotId : String;
    }

    item def BoundModelSelection {
        doc /* The model entry resolved within an authenticated project and
               its immutable model snapshot. ModelAdapter establishes this
               selection and the gateway binds it to the invocation. */
        item scope : EvidenceScope;
        attribute modelEntry : String;
    }

    item def EvidenceExchange {
        doc /* Identity of one provider exchange within an authenticated
               invocation. The gateway binds it to one exact outstanding
               request and accepts at most one matching response. */
        attribute invocationId : String;
        attribute requestId : String;
    }

    enum def CallerRole {
        doc /* Roles established by the protected transport. */
        enum agent;
        enum engineer;
    }

    item def AuthenticatedCaller {
        doc /* Identity and project scope recorded by the broker from the
               protected channel. A caller cannot supply these claims. */
        attribute principalId : String;
        attribute projectId : String;
        attribute role : CallerRole;
    }
}
