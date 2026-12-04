package Stage9UC02Fixtures {
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Dispatch::*;
    private import SysengUC02CorrectionVerificationExecution::*;

    part system : PlanningVerificationSubject;

    item oldRevision : PlanningRevision = new PlanningRevision(
        revisionKey = "old", scenarioNames = ("Report", "Review", "Export"),
        tasksByIdentity = (
            new ImplementationTask(sourceElement = "Export", observableOutcome = "export available"),
            new ImplementationTask(sourceElement = "Report", observableOutcome = "report published"),
            new ImplementationTask(sourceElement = "Review", observableOutcome = "review approves report")));
    item configured : ResolvedPlanningRule = new ResolvedPlanningRule(content = "explicit prerequisites");
    item attempt : PlanningAttempt = new PlanningAttempt(
        allocatedId = "R7", pending = CallRoute::fresh, revisions = oldRevision,
        configuredRules = configured, resolvedRules = configured, saveSucceeded = true);

    item directRequest : StartPlanning = new StartPlanning(callerId = "agent", modelRevision = "old",
        scenarioSelections = ("Report", "X"), observations = attempt);
    item partialRequest : StartPlanning = new StartPlanning(callerId = "agent", modelRevision = "old",
        scenarioSelections = ("Report", "X", "Y"), observations = attempt);
    item correctX : ContinuePlanning = new ContinuePlanning(callerId = "agent", requestId = "R7",
        corrections = new ScenarioSelectionCorrection(unresolvedSelection = "X", replacementSelection = "Review"),
        observations = attempt);
    item complete : CorrectionExample = new CorrectionExample(initial = directRequest, correction = correctX,
        initialBlockers = "X", expectedSelections = ("Report", "Review"), remainingBlockers = (),
        expectedTasks = ("Report", "Review"));
    item partial : CorrectionExample = new CorrectionExample(initial = partialRequest, correction = correctX,
        initialBlockers = ("X", "Y"), expectedSelections = ("Report", "Review", "Y"), remainingBlockers = "Y",
        expectedTasks = ());
    item saveRequest : StartPlanning = new StartPlanning(callerId = "agent", modelRevision = "old",
        scenarioSelections = ("Report", "Review"), observations = attempt);
}
