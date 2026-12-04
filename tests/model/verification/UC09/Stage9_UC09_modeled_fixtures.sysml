package Stage9UC09Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC09Workflow::*;
    private import SysengUC09TraceEvidence::*;
    private import SysengUC09VerificationExecution::*;

    part system : Syseng;

    item functionSelection : VerificationExample = new VerificationExample(
        selection = "function",
        endpoints = (
            new TraceEndpoint(
                selectionKey = "function",
                endpointId = "f",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "action",
                endpointId = "a",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "in scope",
                endpointId = "empty",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "outside",
                endpointId = "other",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = true),
            new TraceEndpoint(
                selectionKey = "unknown",
                endpointId = "unknown",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false)),
        candidates = (
            new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true),
            new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false),
            new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false),
            new RealisationEvidence(
                functionId = "similar.f",
                actionId = "unrelated",
                establishedInScope = true)),
        expected = new ExpectedReply(
            counterparts = ("a", "b"),
            clarificationFor = (),
            traceGapFor = (),
            outsideScopeFor = ()));

    item actionSelection : VerificationExample = new VerificationExample(
        selection = "action",
        endpoints = (
            new TraceEndpoint(
                selectionKey = "function",
                endpointId = "f",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "action",
                endpointId = "a",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "in scope",
                endpointId = "empty",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "outside",
                endpointId = "other",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = true),
            new TraceEndpoint(
                selectionKey = "unknown",
                endpointId = "unknown",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false)),
        candidates = (
            new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true),
            new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false),
            new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false),
            new RealisationEvidence(
                functionId = "similar.f",
                actionId = "unrelated",
                establishedInScope = true)),
        expected = new ExpectedReply(
            counterparts = ("f", "g"),
            clarificationFor = (),
            traceGapFor = (),
            outsideScopeFor = ()));

    item missing : VerificationExample = new VerificationExample(
        selection = "function",
        endpoints = (
            new TraceEndpoint(
                selectionKey = "function",
                endpointId = "f",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "action",
                endpointId = "a",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "in scope",
                endpointId = "empty",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "outside",
                endpointId = "other",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = true),
            new TraceEndpoint(
                selectionKey = "unknown",
                endpointId = "unknown",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false)),
        candidates = (
            new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true),
            new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false),
            new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false),
            new RealisationEvidence(
                functionId = "similar.f",
                actionId = "unrelated",
                establishedInScope = true)),
        expected = new ExpectedReply(
            counterparts = ("a", "b"),
            clarificationFor = (),
            traceGapFor = (),
            outsideScopeFor = ()));

    item inScope : VerificationExample = new VerificationExample(
        selection = "missing",
        endpoints = (
            new TraceEndpoint(
                selectionKey = "function",
                endpointId = "f",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "action",
                endpointId = "a",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "in scope",
                endpointId = "empty",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "outside",
                endpointId = "other",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = true),
            new TraceEndpoint(
                selectionKey = "unknown",
                endpointId = "unknown",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false)),
        candidates = (
            new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true),
            new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false),
            new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false),
            new RealisationEvidence(
                functionId = "similar.f",
                actionId = "unrelated",
                establishedInScope = true)),
        expected = new ExpectedReply(
            counterparts = (),
            clarificationFor = ("missing"),
            traceGapFor = (),
            outsideScopeFor = ()));

    item outOfScope : VerificationExample = new VerificationExample(
        selection = "function",
        endpoints = (
            new TraceEndpoint(
                selectionKey = "function",
                endpointId = "f",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "action",
                endpointId = "a",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "in scope",
                endpointId = "empty",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "outside",
                endpointId = "other",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = true),
            new TraceEndpoint(
                selectionKey = "unknown",
                endpointId = "unknown",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false)),
        candidates = (
            new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true),
            new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false),
            new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false),
            new RealisationEvidence(
                functionId = "similar.f",
                actionId = "unrelated",
                establishedInScope = true)),
        expected = new ExpectedReply(
            counterparts = ("a", "b"),
            clarificationFor = (),
            traceGapFor = (),
            outsideScopeFor = ()));

    item unknownScope : VerificationExample = new VerificationExample(
        selection = "in scope",
        endpoints = (
            new TraceEndpoint(
                selectionKey = "function",
                endpointId = "f",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "action",
                endpointId = "a",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "in scope",
                endpointId = "empty",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "outside",
                endpointId = "other",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = true),
            new TraceEndpoint(
                selectionKey = "unknown",
                endpointId = "unknown",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false)),
        candidates = (
            new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true),
            new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false),
            new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false),
            new RealisationEvidence(
                functionId = "similar.f",
                actionId = "unrelated",
                establishedInScope = true)),
        expected = new ExpectedReply(
            counterparts = (),
            clarificationFor = (),
            traceGapFor = ("in scope"),
            outsideScopeFor = ()));

    item freshAfterRefusal : VerificationExample = new VerificationExample(
        selection = "function",
        endpoints = (
            new TraceEndpoint(
                selectionKey = "function",
                endpointId = "f",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "action",
                endpointId = "a",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "in scope",
                endpointId = "empty",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false),
            new TraceEndpoint(
                selectionKey = "outside",
                endpointId = "other",
                endpointKind = EndpointKind::actionEndpoint,
                knownOutside = true),
            new TraceEndpoint(
                selectionKey = "unknown",
                endpointId = "unknown",
                endpointKind = EndpointKind::functionEndpoint,
                knownOutside = false)),
        candidates = (
            new RealisationEvidence(functionId = "f", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "b", establishedInScope = true),
            new RealisationEvidence(functionId = "g", actionId = "a", establishedInScope = true),
            new RealisationEvidence(functionId = "f", actionId = "nearby", establishedInScope = false),
            new RealisationEvidence(functionId = "related", actionId = "a", establishedInScope = false),
            new RealisationEvidence(
                functionId = "similar.f",
                actionId = "unrelated",
                establishedInScope = true)),
        expected = new ExpectedReply(
            counterparts = ("a", "b"),
            clarificationFor = (),
            traceGapFor = (),
            outsideScopeFor = ()));
}
