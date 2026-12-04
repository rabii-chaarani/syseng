package SysengUC09ResolvedTrace {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC09TraceEvidence::*;

    action def AssessResolvedTrace {
        doc /* Evaluate the qualifying links for one uniquely resolved endpoint. */
        in item endpoint : TraceEndpoint;
        in item evidence : RealisationEvidence[*];
        out item reply : TraceReply;
        attribute established : String[*];

        first start;
        then action qualifyLinks { assign established := Correspondences(endpoint, evidence); }
        then linkResult;
        decide linkResult;
        if established->notEmpty() then presentCounterparts;
        else reportGap;
        action presentCounterparts { assign reply := new TraceReply(counterparts = established); }
        then done;

        action reportGap {
            assign reply := new TraceReply(traceGapFor = endpoint.selectionKey,
                outsideScopeFor = if endpoint.knownOutside ? endpoint.selectionKey else ());
        }
        then done;
    }
}
