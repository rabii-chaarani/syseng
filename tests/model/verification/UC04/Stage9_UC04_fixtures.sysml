package Stage9UC04Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC04Workflow::*;
    private import SysengUC04ScaffoldVerificationExecution::ScaffoldExample;

    part system : Syseng;

    item original : ScaffoldSubmission = new ScaffoldSubmission(
        components = (new ModelledComponent(componentName = "Core", owningComponents = ()),
                      new ModelledComponent(componentName = "Worker", owningComponents = "Core")));
    item changed : ScaffoldSubmission = new ScaffoldSubmission(
        components = (new ModelledComponent(componentName = "Service", owningComponents = ()),
                      new ModelledComponent(componentName = "Worker", owningComponents = "Service")));

    item originalLayout : RepositoryScaffold = new RepositoryScaffold(
        directories = (new DirectoryPlacement(segments = "Core"),
                      new DirectoryPlacement(segments = ("Core", "Worker"))));
    item changedLayout : RepositoryScaffold = new RepositoryScaffold(
        directories = (new DirectoryPlacement(segments = "Service"),
                      new DirectoryPlacement(segments = ("Service", "Worker"))));

    item baseline : ScaffoldExample = new ScaffoldExample(submission = original, expected = originalLayout);
    item relocated : ScaffoldExample = new ScaffoldExample(submission = changed, expected = changedLayout);
    item empty : ScaffoldExample = new ScaffoldExample(
        submission = new ScaffoldSubmission(components = ()),
        expected = new RepositoryScaffold(directories = ()));
    item wrongPlacement : ScaffoldExample = new ScaffoldExample(submission = original, expected = changedLayout);
}
