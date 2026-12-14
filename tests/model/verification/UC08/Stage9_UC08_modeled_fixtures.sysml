package Stage9UC08Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC08Exercise::ScenarioRequest;
    private import SysengUC08VerificationExecution::*;

    part system : Syseng;

    item multipleBlockers : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("unreadable", "unresolved")),
        expected = new ExpectedReply(
            reason = ("cannot read M"),
            hasEvidence = false,
            actions = (),
            states = (),
            outputs = ()));

    item unreadable : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("unreadable")),
        expected = new ExpectedReply(
            reason = ("cannot read M"),
            hasEvidence = false,
            actions = (),
            states = (),
            outputs = ()));

    item unresolved : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("unresolved")),
        expected = new ExpectedReply(
            reason = ("no scenario S"),
            hasEvidence = false,
            actions = (),
            states = (),
            outputs = ()));

    item missingInput : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("missingInput")),
        expected = new ExpectedReply(
            reason = ("missing input speed"),
            hasEvidence = false,
            actions = (),
            states = (),
            outputs = ()));

    item missingBehaviour : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("missingBehaviour")),
        expected = new ExpectedReply(
            reason = ("missing start action"),
            hasEvidence = false,
            actions = (),
            states = (),
            outputs = ()));

    item fast : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("fast")),
        expected = new ExpectedReply(
            reason = (),
            hasEvidence = true,
            actions = ("begin", "finish"),
            states = ("entered M::S fast"),
            outputs = ("M fast")));

    item slow : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("slow")),
        expected = new ExpectedReply(
            reason = (),
            hasEvidence = true,
            actions = ("begin", "sample", "sample", "finish"),
            states = ("entered M::S slow"),
            outputs = ("M slow")));

    item missingLater : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("missingLater")),
        expected = new ExpectedReply(
            reason = ("missing downstream behaviour"),
            hasEvidence = true,
            actions = ("begin"),
            states = ("entered M::S missingLater"),
            outputs = ("M missingLater")));

    item timedOut : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("timedOut")),
        expected = new ExpectedReply(
            reason = ("timer interrupted execution"),
            hasEvidence = true,
            actions = ("begin", "sample"),
            states = ("entered M::S timedOut"),
            outputs = ("M timedOut")));

    item immediateStop : VerificationExample = new VerificationExample(
        request = new ScenarioRequest(
            modelKey = "M",
            scenarioKey = "S",
            suppliedInputs = ("immediateStop")),
        expected = new ExpectedReply(
            reason = ("execution interrupted at start"),
            hasEvidence = true,
            actions = (),
            states = (),
            outputs = ()));
}
