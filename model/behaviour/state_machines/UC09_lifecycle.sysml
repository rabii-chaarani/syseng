package SysengUC09Lifecycle {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC09TraceEvidence::*;
    private import SysengUC09Workflow::TraceSelectionWorkflow;

    state def UC09InvocationLifecycle {
        doc /* One instance starts with one submission's bound inputs. Its retained
               reply is initially absent and belongs to that invocation. */
        attribute submittedSelection : String;
        ref item submittedEndpoints : TraceEndpoint[*];
        ref item submittedCandidates : RealisationEvidence[*];
        ref item retainedReply : TraceReply[0..1];

        entry; then evaluating;
        state evaluating {
            entry action evaluate {
                first start;
                then action runTrace : TraceSelectionWorkflow {
                    in attribute :>> selection = submittedSelection;
                    in item :>> endpoints = submittedEndpoints;
                    in item :>> candidates = submittedCandidates;
                }
                then action retainReply { assign retainedReply := runTrace.reply; }
                then done;
            }
        }

        transition answer first evaluating
            if retainedReply->notEmpty() then answered;
        state answered;
    }

    dependency from UC09InvocationLifecycle::answer
        to SysengUC09Verification::VerifyBidirectionalFunctionActionTraces,
           SysengUC09Verification::VerifyTraceSelectionAndCorrespondenceGaps;
}
