package SysengUC05Lifecycle {
    private import SequenceFunctions::*;
    private import SysengUC05Evidence::*;
    private import SysengUC05Workflow::GenerateSourceCodeWorkflow;
    private import SysengWorkflowContracts::SourceFile;

    item def SourceInvocationInput {
        doc /* Internal input for the admitted invocation. The caller supplies
               the request. The local emitter is consulted after admission and
               assessment. Model traces supply the resulting observation here. */
        item request : SourceRequest;
        item emission : SourceEmission[0..1];
    }

    calc def FilesDelivered {
        doc /* Both delivery states require a retained reply containing files. */
        in item result : GenerationReply[0..1];
        return attribute hasFiles : ScalarValues::Boolean =
            result->notEmpty() and result.returnedFiles->notEmpty();
    }

    state def UC05InvocationLifecycle {
        doc /* Each invocation accepts the first request dispatched to it. A
               correction starts another instance, preserving the earlier reply. */
        ref item currentRequest : SourceRequest[0..1];
        ref item pendingEmission : SourceEmission[0..1];
        ref item reply : GenerationReply[0..1];
        ref item files : SourceFile[*] ordered;
        attribute executionFault : ScalarValues::String[0..1];

        entry; then awaitingSubmission;
        state awaitingSubmission;
        transition submit first awaitingSubmission
            accept input : SourceInvocationInput
            do action {
                assign currentRequest := input.request;
                assign pendingEmission := input.emission;
            }
            then evaluating;

        state evaluating {
            entry action evaluate {
                first start;
                then action run : GenerateSourceCodeWorkflow {
                    in item :>> request = currentRequest;
                    in item :>> emission = pendingEmission;
                }
                then action retainReply {
                    assign reply := run.reply;
                    assign files := run.files;
                    assign executionFault := run.executionFault;
                    assign pendingEmission := ();
                }
                then done;
            }
        }
        transition deliverSupported first evaluating
            if FilesDelivered(reply) and not reply.incomplete
            then delivered;
        transition deliverPartial first evaluating
            if FilesDelivered(reply) and reply.incomplete
            then deliveredIncomplete;
        transition reportBlocker first evaluating
            if reply->notEmpty() and reply.returnedFiles->isEmpty() and reply.blockers->notEmpty()
            then blocked;
        transition reportExecutionFault first evaluating
            if executionFault->notEmpty()
            then executionFailed;
        state delivered;
        state deliveredIncomplete;
        state blocked;
        state executionFailed;
    }

    dependency from UC05InvocationLifecycle::deliverSupported to SysengUC05Verification::VerifyCompleteSupportedSourceOutput;
    dependency from UC05InvocationLifecycle::deliverPartial to SysengUC05Verification::VerifyCompleteSupportedSourceOutput,
        SysengUC05Verification::VerifyPartialAndZeroFileGeneration;
    dependency from UC05InvocationLifecycle::reportBlocker to SysengUC05Verification::VerifyPartialAndZeroFileGeneration,
        SysengUC05Verification::VerifyUnusableCodeGenerationInputs;
    dependency from UC05InvocationLifecycle::reportExecutionFault to SysengUC05Verification::VerifyCompleteSupportedSourceOutput;
    dependency from UC05InvocationLifecycle::submit to SysengUC05Verification::VerifyUnusableCodeGenerationInputs;
}
