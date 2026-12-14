package SysengUC03Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC03Structure::*;
    private import SysengUC03Workflow::GenerateComponentStructureWorkflow;

    item def GenerationRequest {
        doc /* One submission carries its own model, component selection and intended use. */
        ref submittedModel : SubmittedModel;
        attribute selection : String;
        attribute intendedUse : StructureUse;
    }

    state def UC03InvocationLifecycle {
        doc /* Each independent call, including a retry, starts a fresh instance.
               The first submission dispatched to an instance owns its result.
               Extra submissions to that instance have no enabled transition. */
        ref item currentRequest : GenerationRequest[0..1];
        ref item structure : ComponentStructure[0..1];
        ref item failure : GenerationFailure[0..1];

        entry; then awaitingSubmission;
        state awaitingSubmission;
        transition submit first awaitingSubmission
            accept request : GenerationRequest
            do action { assign currentRequest := request; }
            then evaluating;

        state evaluating {
            entry action evaluate {
                first start;
                then action run : GenerateComponentStructureWorkflow {
                    in item :>> modelInput = currentRequest.submittedModel;
                    in attribute :>> selectionKey = currentRequest.selection;
                    in attribute :>> intendedUse = currentRequest.intendedUse;
                }
                then action retainReply {
                    assign structure := run.structure;
                    assign failure := run.failure;
                }
                then done;
            }
        }

        transition succeed first evaluating
            if structure->notEmpty() and failure->isEmpty() then structureReturned;
        transition blockGeneration first evaluating
            if failure->notEmpty() and structure->isEmpty() then failureReported;
        state structureReturned;
        state failureReported;
    }

    dependency from UC03InvocationLifecycle::submit to SysengUC03Verification::VerifyRetryUsesNewSubmission;
    dependency from UC03InvocationLifecycle::succeed to SysengUC03Verification::VerifyReturnedComponentStructure,
        SysengUC03Verification::VerifyGenerationIsReadOnly;
    dependency from UC03InvocationLifecycle::blockGeneration to SysengUC03Verification::VerifyBlockedGenerationReport,
        SysengUC03Verification::VerifyGenerationIsReadOnly;
}
