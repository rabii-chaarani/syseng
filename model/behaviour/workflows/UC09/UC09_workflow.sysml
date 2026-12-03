package SysengUC09Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC09TraceEvidence::*;
    private import SysengUC09ResolvedTrace::AssessResolvedTrace;
    private import SysengUC09::TraceAFunctionOrModelAction;
    private import SysengSystem::Syseng;

    action def TraceSelectionWorkflow {
        doc /* Resolve one submitted selection using the evidence for this invocation. */
        in attribute selection : String;
        in item endpoints : TraceEndpoint[*];
        in item candidates : RealisationEvidence[*];
        out item reply : TraceReply;
        ref matches : TraceEndpoint[*];

        first start;
        then action resolveSelection {
            assign matches := endpoints->select { in endpoint : TraceEndpoint;
                endpoint.selectionKey == selection };
        }
        then resolution;
        decide resolution;
        if matches->size() == 1 then assess;
        else requestClarification;
        action requestClarification { assign reply := new TraceReply(clarificationFor = selection); }
        then done;

        action assess : AssessResolvedTrace {
            in item :>> endpoint = matches#(1);
            in item :>> evidence = candidates;
        }
        then action present { assign reply := assess.reply; }
        then done;
    }

    part syseng : Syseng { perform action traceSelection : TraceSelectionWorkflow; }
    dependency useCaseTrace from TraceSelectionWorkflow to TraceAFunctionOrModelAction;
}
