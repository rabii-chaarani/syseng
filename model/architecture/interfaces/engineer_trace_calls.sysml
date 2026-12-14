package SysengEngineerTraceInterfaces {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengUC09TraceEvidence::*;
    private import SysengUC10Evidence::VerificationReply;

    item def TraceCorrespondences :> EngineerCall {
        doc /* Selects a model action or implementation function for
               bidirectional tracing in the pinned model and repository. */
        item model : ModelSelection;
        item repository : SnapshotSelection;
        attribute endpointKind : EndpointKind;
        attribute selection : String;
    }

    item def CorrespondenceReply :> WorkflowReply, TraceReply {
        doc /* Reports qualifying counterparts, clarification or gaps. */
    }

    item def VerifyLinkedBehaviour :> EngineerCall {
        doc /* Selects the behavior and verification case in context.
               Syseng resolves the linked check and observes the tested build. */
        item model : ModelSelection;
        item repository : SnapshotSelection;
        attribute behaviour : String;
        attribute caseId : String;
        attribute requestedBuild : String[0..1];
    }

    item def LinkedVerificationReply :> WorkflowReply, VerificationReply {
        doc /* Reports pass, fail or inconclusive with available
               observations. Conclusive replies include the model revision
               and the actual tested build. */
    }
}
