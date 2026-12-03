package Stage9UC15RetryFixtures {
    private import Stage9UC15Fixtures::*;
    private import SysengUC15RetryVerificationExecution::RetryExample;

    item restoredWorkflow : RetryExample = new RetryExample(initial = workflowMissing, retried = permitted);
    item restoredTool : RetryExample = new RetryExample(initial = toolUnavailable, retried = permitted);
    item correctedRoute : RetryExample = new RetryExample(initial = wrongRoute, retried = permitted);
    item correctedStep : RetryExample = new RetryExample(initial = wrongStep, retried = permitted);
    item changedWorkflowStillBlocked : RetryExample = new RetryExample(initial = wrongStep, retried = revisedWorkflow);
    item correctedRouteWrongStep : RetryExample = new RetryExample(initial = combinedBypass, retried = wrongStep);
}
