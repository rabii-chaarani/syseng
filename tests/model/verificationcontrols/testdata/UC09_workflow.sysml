package UC09Trace { private import ScalarValues::*;
        private import SysengUC09Workflow::*; private import SysengUC09TraceEvidence::*;
        action exercise { out attribute counterparts0 : String[*];
out attribute clarificationFor0 : String[*];
out attribute traceGapFor0 : String[*];
out attribute outsideScopeFor0 : String[*];
out attribute counterparts1 : String[*];
out attribute clarificationFor1 : String[*];
out attribute traceGapFor1 : String[*];
out attribute outsideScopeFor1 : String[*];
out attribute counterparts2 : String[*];
out attribute clarificationFor2 : String[*];
out attribute traceGapFor2 : String[*];
out attribute outsideScopeFor2 : String[*];
out attribute counterparts3 : String[*];
out attribute clarificationFor3 : String[*];
out attribute traceGapFor3 : String[*];
out attribute outsideScopeFor3 : String[*];
out attribute counterparts4 : String[*];
out attribute clarificationFor4 : String[*];
out attribute traceGapFor4 : String[*];
out attribute outsideScopeFor4 : String[*];
out attribute counterparts5 : String[*];
out attribute clarificationFor5 : String[*];
out attribute traceGapFor5 : String[*];
out attribute outsideScopeFor5 : String[*];
out attribute counterparts6 : String[*];
out attribute clarificationFor6 : String[*];
out attribute traceGapFor6 : String[*];
out attribute outsideScopeFor6 : String[*];
out attribute counterparts7 : String[*];
out attribute clarificationFor7 : String[*];
out attribute traceGapFor7 : String[*];
out attribute outsideScopeFor7 : String[*];
out attribute counterparts8 : String[*];
out attribute clarificationFor8 : String[*];
out attribute traceGapFor8 : String[*];
out attribute outsideScopeFor8 : String[*];
out attribute counterparts9 : String[*];
out attribute clarificationFor9 : String[*];
out attribute traceGapFor9 : String[*];
out attribute outsideScopeFor9 : String[*];
first start;
then action call0 : TraceSelectionWorkflow {
            in attribute :>> selection = "function";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect0 { assign counterparts0 := call0.reply.counterparts; assign clarificationFor0 := call0.reply.clarificationFor; assign traceGapFor0 := call0.reply.traceGapFor; assign outsideScopeFor0 := call0.reply.outsideScopeFor; }
then action call1 : TraceSelectionWorkflow {
            in attribute :>> selection = "action";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect1 { assign counterparts1 := call1.reply.counterparts; assign clarificationFor1 := call1.reply.clarificationFor; assign traceGapFor1 := call1.reply.traceGapFor; assign outsideScopeFor1 := call1.reply.outsideScopeFor; }
then action call2 : TraceSelectionWorkflow {
            in attribute :>> selection = "function";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect2 { assign counterparts2 := call2.reply.counterparts; assign clarificationFor2 := call2.reply.clarificationFor; assign traceGapFor2 := call2.reply.traceGapFor; assign outsideScopeFor2 := call2.reply.outsideScopeFor; }
then action call3 : TraceSelectionWorkflow {
            in attribute :>> selection = "missing";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect3 { assign counterparts3 := call3.reply.counterparts; assign clarificationFor3 := call3.reply.clarificationFor; assign traceGapFor3 := call3.reply.traceGapFor; assign outsideScopeFor3 := call3.reply.outsideScopeFor; }
then action call4 : TraceSelectionWorkflow {
            in attribute :>> selection = "function";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect4 { assign counterparts4 := call4.reply.counterparts; assign clarificationFor4 := call4.reply.clarificationFor; assign traceGapFor4 := call4.reply.traceGapFor; assign outsideScopeFor4 := call4.reply.outsideScopeFor; }
then action call5 : TraceSelectionWorkflow {
            in attribute :>> selection = "in scope";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect5 { assign counterparts5 := call5.reply.counterparts; assign clarificationFor5 := call5.reply.clarificationFor; assign traceGapFor5 := call5.reply.traceGapFor; assign outsideScopeFor5 := call5.reply.outsideScopeFor; }
then action call6 : TraceSelectionWorkflow {
            in attribute :>> selection = "function";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect6 { assign counterparts6 := call6.reply.counterparts; assign clarificationFor6 := call6.reply.clarificationFor; assign traceGapFor6 := call6.reply.traceGapFor; assign outsideScopeFor6 := call6.reply.outsideScopeFor; }
then action call7 : TraceSelectionWorkflow {
            in attribute :>> selection = "outside";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect7 { assign counterparts7 := call7.reply.counterparts; assign clarificationFor7 := call7.reply.clarificationFor; assign traceGapFor7 := call7.reply.traceGapFor; assign outsideScopeFor7 := call7.reply.outsideScopeFor; }
then action call8 : TraceSelectionWorkflow {
            in attribute :>> selection = "function";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect8 { assign counterparts8 := call8.reply.counterparts; assign clarificationFor8 := call8.reply.clarificationFor; assign traceGapFor8 := call8.reply.traceGapFor; assign outsideScopeFor8 := call8.reply.outsideScopeFor; }
then action call9 : TraceSelectionWorkflow {
            in attribute :>> selection = "unknown";
            in item :>> endpoints = (new TraceEndpoint(selectionKey = "function", endpointId = "f", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "action", endpointId = "a", endpointKind = EndpointKind::actionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "in scope", endpointId = "empty", endpointKind = EndpointKind::functionEndpoint, knownOutside = false), new TraceEndpoint(selectionKey = "outside", endpointId = "other", endpointKind = EndpointKind::actionEndpoint, knownOutside = true), new TraceEndpoint(selectionKey = "unknown", endpointId = "unknown", endpointKind = EndpointKind::functionEndpoint, knownOutside = false));
            in item :>> candidates = (new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true), new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true), new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false), new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false), new RealisationEvidence(functionId = "similar.f", actionId = "unrelated", establishedInScope = true));
        }
then action inspect9 { assign counterparts9 := call9.reply.counterparts; assign clarificationFor9 := call9.reply.clarificationFor; assign traceGapFor9 := call9.reply.traceGapFor; assign outsideScopeFor9 := call9.reply.outsideScopeFor; }
then done; } }