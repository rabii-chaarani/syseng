package UC09Fixture { private import SysengUC09Lifecycle::*;
private import ScalarValues::*; private import SysengUC09TraceEvidence::*;
part forward { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = (new TraceEndpoint(selectionKey = "selected", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            ref item :>> submittedCandidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "related", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false));
        } }
part fromAction { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = (new TraceEndpoint(selectionKey = "selected", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false));
            ref item :>> submittedCandidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "related", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false));
        } }
part missing { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = ();
            ref item :>> submittedCandidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "related", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false));
        } }
part ambiguous { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = (new TraceEndpoint(selectionKey = "selected", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "selected", endpointId = "g", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            ref item :>> submittedCandidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "related", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false));
        } }
part corrected { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = (new TraceEndpoint(selectionKey = "selected", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            ref item :>> submittedCandidates = (new RealisationEvidence(functionId = "f", actionId = "fresh", establishedInScope = true));
        } }
part inScope { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = (new TraceEndpoint(selectionKey = "selected", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            ref item :>> submittedCandidates = (new RealisationEvidence(functionId = "f", actionId = "unsupported", establishedInScope = false));
        } }
part outside { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = (new TraceEndpoint(selectionKey = "selected", endpointId = "other", endpointKind = EndpointKind::functionEndpoint, knownOutside = true));
            ref item :>> submittedCandidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "related", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false));
        } }
part unknown { exhibit state life : UC09InvocationLifecycle {
            attribute :>> submittedSelection = "selected";
            ref item :>> submittedEndpoints = (new TraceEndpoint(selectionKey = "selected", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            ref item :>> submittedCandidates = ();
        } }
action inspect {
out attribute forward_counterparts : String[*];
out attribute forward_clarificationFor : String[*];
out attribute forward_traceGapFor : String[*];
out attribute forward_outsideScopeFor : String[*];
out attribute fromAction_counterparts : String[*];
out attribute fromAction_clarificationFor : String[*];
out attribute fromAction_traceGapFor : String[*];
out attribute fromAction_outsideScopeFor : String[*];
out attribute missing_counterparts : String[*];
out attribute missing_clarificationFor : String[*];
out attribute missing_traceGapFor : String[*];
out attribute missing_outsideScopeFor : String[*];
out attribute ambiguous_counterparts : String[*];
out attribute ambiguous_clarificationFor : String[*];
out attribute ambiguous_traceGapFor : String[*];
out attribute ambiguous_outsideScopeFor : String[*];
out attribute corrected_counterparts : String[*];
out attribute corrected_clarificationFor : String[*];
out attribute corrected_traceGapFor : String[*];
out attribute corrected_outsideScopeFor : String[*];
out attribute inScope_counterparts : String[*];
out attribute inScope_clarificationFor : String[*];
out attribute inScope_traceGapFor : String[*];
out attribute inScope_outsideScopeFor : String[*];
out attribute outside_counterparts : String[*];
out attribute outside_clarificationFor : String[*];
out attribute outside_traceGapFor : String[*];
out attribute outside_outsideScopeFor : String[*];
out attribute unknown_counterparts : String[*];
out attribute unknown_clarificationFor : String[*];
out attribute unknown_traceGapFor : String[*];
out attribute unknown_outsideScopeFor : String[*];
first start; then accept after 1 [SI::s];
then action readReplies {
assign forward_counterparts := forward.life.retainedReply.counterparts;
assign forward_clarificationFor := forward.life.retainedReply.clarificationFor;
assign forward_traceGapFor := forward.life.retainedReply.traceGapFor;
assign forward_outsideScopeFor := forward.life.retainedReply.outsideScopeFor;
assign fromAction_counterparts := fromAction.life.retainedReply.counterparts;
assign fromAction_clarificationFor := fromAction.life.retainedReply.clarificationFor;
assign fromAction_traceGapFor := fromAction.life.retainedReply.traceGapFor;
assign fromAction_outsideScopeFor := fromAction.life.retainedReply.outsideScopeFor;
assign missing_counterparts := missing.life.retainedReply.counterparts;
assign missing_clarificationFor := missing.life.retainedReply.clarificationFor;
assign missing_traceGapFor := missing.life.retainedReply.traceGapFor;
assign missing_outsideScopeFor := missing.life.retainedReply.outsideScopeFor;
assign ambiguous_counterparts := ambiguous.life.retainedReply.counterparts;
assign ambiguous_clarificationFor := ambiguous.life.retainedReply.clarificationFor;
assign ambiguous_traceGapFor := ambiguous.life.retainedReply.traceGapFor;
assign ambiguous_outsideScopeFor := ambiguous.life.retainedReply.outsideScopeFor;
assign corrected_counterparts := corrected.life.retainedReply.counterparts;
assign corrected_clarificationFor := corrected.life.retainedReply.clarificationFor;
assign corrected_traceGapFor := corrected.life.retainedReply.traceGapFor;
assign corrected_outsideScopeFor := corrected.life.retainedReply.outsideScopeFor;
assign inScope_counterparts := inScope.life.retainedReply.counterparts;
assign inScope_clarificationFor := inScope.life.retainedReply.clarificationFor;
assign inScope_traceGapFor := inScope.life.retainedReply.traceGapFor;
assign inScope_outsideScopeFor := inScope.life.retainedReply.outsideScopeFor;
assign outside_counterparts := outside.life.retainedReply.counterparts;
assign outside_clarificationFor := outside.life.retainedReply.clarificationFor;
assign outside_traceGapFor := outside.life.retainedReply.traceGapFor;
assign outside_outsideScopeFor := outside.life.retainedReply.outsideScopeFor;
assign unknown_counterparts := unknown.life.retainedReply.counterparts;
assign unknown_clarificationFor := unknown.life.retainedReply.clarificationFor;
assign unknown_traceGapFor := unknown.life.retainedReply.traceGapFor;
assign unknown_outsideScopeFor := unknown.life.retainedReply.outsideScopeFor;
} then done; } }