package Stage9UC04Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC04Workflow::*;
    private import SysengUC04VerificationExecution::*;

    part system : Syseng;

    item readFailed : VerificationExample = new VerificationExample(
        submitted = new ScaffoldSubmission(
            readDiagnostic = ("model cannot be read"),
            layoutDiagnostic = ("ownership is ambiguous"),
            components = (
                new ModelledComponent(componentName = "Core", owningComponents = ()),
                new ModelledComponent(componentName = "Worker", owningComponents = ("Core")))),
        expected = new ExpectedReply(
            hasScaffold = false,
            reason = ("model cannot be read"),
            count = 0,
            segments = ()));

    item layoutFailed : VerificationExample = new VerificationExample(
        submitted = new ScaffoldSubmission(
            readDiagnostic = (),
            layoutDiagnostic = ("owner of Worker is unresolved"),
            components = (
                new ModelledComponent(componentName = "Service", owningComponents = ()),
                new ModelledComponent(componentName = "Worker", owningComponents = ("Service")))),
        expected = new ExpectedReply(
            hasScaffold = false,
            reason = ("owner of Worker is unresolved"),
            count = 0,
            segments = ()));

    item corrected : VerificationExample = new VerificationExample(
        submitted = new ScaffoldSubmission(
            readDiagnostic = (),
            layoutDiagnostic = (),
            components = (
                new ModelledComponent(componentName = "Pipeline", owningComponents = ()),
                new ModelledComponent(componentName = "Stage", owningComponents = ("Pipeline")),
                new ModelledComponent(componentName = "Worker", owningComponents = ("Pipeline", "Stage")))),
        expected = new ExpectedReply(
            hasScaffold = true,
            reason = (),
            count = 3,
            segments = ("Pipeline", "Pipeline", "Stage", "Pipeline", "Stage", "Worker")));

    item unreadableOnly : VerificationExample = new VerificationExample(
        submitted = new ScaffoldSubmission(readDiagnostic = "model cannot be read", layoutDiagnostic = (), components = ()),
        expected = new ExpectedReply(hasScaffold = false, reason = "model cannot be read", count = 0, segments = ()));
}
