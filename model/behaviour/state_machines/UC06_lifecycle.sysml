package SysengUC06Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC06Evidence::*;
    private import SysengUC06Workflow::InvestigateFeatureWorkflow;

    item def InvestigationSubmission {
        doc /* The request and its associated evidence are dispatched together. */
        ref request : InvestigationRequest;
        ref features : FeatureEvidence[*];
    }

    state def InvestigationInvocationLifecycle {
        doc /* Each independent investigation has its own instance and response.
               Only the first submission dispatched to this instance is accepted. */
        ref item acceptedSubmission : InvestigationSubmission[0..1];
        ref item context : InvestigationContext[0..1];
        attribute clarification : String[0..1];

        entry; then awaitingSubmission;
        state awaitingSubmission;
        transition dispatch first awaitingSubmission
            accept submission : InvestigationSubmission
            do action { assign acceptedSubmission := submission; }
            then investigating;

        state investigating {
            entry action evaluate {
                first start;
                then action run : InvestigateFeatureWorkflow {
                    in item :>> request = acceptedSubmission.request;
                    in item :>> features = acceptedSubmission.features;
                }
                then action retainReply {
                    assign context := run.context;
                    assign clarification := run.clarification;
                }
                then done;
            }
        }

        transition clarify first investigating
            if clarification->notEmpty() and context->isEmpty() then clarificationReturned;
        transition deliverContext first investigating
            if context->notEmpty() and clarification->isEmpty() then contextReturned;
        state clarificationReturned;
        state contextReturned;
    }

    dependency from InvestigationInvocationLifecycle::clarify
        to SysengUC06Verification::VerifyFeatureSelectionAndEvidenceGaps;
    dependency from InvestigationInvocationLifecycle::deliverContext
        to SysengUC06Verification::VerifyResolvedFeatureInvestigation,
           SysengUC06Verification::VerifyFeatureSelectionAndEvidenceGaps;
}
