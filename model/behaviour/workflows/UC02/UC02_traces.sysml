package SysengUC02WorkflowTraces {
    private import SysengUC02Requirements::*;
    private import SysengUC02Verification::*;

    dependency workflowR01 from SysengUC02Candidate::BuildCandidate, SysengUC02Selections::PrepareSelections
        to generateImplementationPlanFromSelectedScenarios, VerifyRequestedRevisionAndConfiguredRules;
    dependency workflowR02 from SysengUC02Admission::AdmitPlanningCall
        to respondToAgentPlanningCalls, VerifyPlanningResponsesReachTheirCallers;
    dependency workflowR03 from SysengUC02Selections::PrepareSelections
        to handleUnresolvedScenarioSelections, VerifyScenarioSelectionCorrection;
    dependency workflowR04 from SysengUC02Rules::ResolveRulesForRequest
        to reportUnresolvedPlanningRules, VerifyMissingRuleConfiguration, VerifyUnresolvedRuleRetryOnSameRequest;
    dependency workflowBlockingGaps from SysengUC02Inspect::InspectScope::assessGaps,
        SysengUC02Inspect::InspectScope::replyBlockingGaps
        to generateImplementationPlanFromSelectedScenarios, VerifyBlockingPlanningGaps;
    dependency workflowR06 from SysengUC02Inspect::InspectScope::collectPrerequisites
        to limitPlanToSelectedScenarios, VerifyPlanScope;
    dependency workflowR07 from SysengUC02Inspect::InspectScope::assessGaps
        to describeScenarioTasks, VerifyScenarioTaskDetails;
    dependency workflowR08 from SysengUC02Inspect::InspectScope::assessGaps,
        SysengUC02Candidate::BuildCandidate::generateCandidate
        to orderPlanByPrerequisites, VerifyPrerequisiteOrder;
    dependency workflowR09 from SysengUC02Admission::AdmitPlanningCall, SysengUC02Candidate::BuildCandidate::generateCandidate
        to produceDeterministicPlan, VerifyDeterministicPlans;
    dependency workflowR10 from SysengUC02Save::SaveAndReturn
        to saveCompletedRequestAndPlan, VerifyRequestAndPlanSavedBeforeReturn, VerifyFailedSaveRetryOnSameRequest;
    dependency workflowR11 from SysengUC02Save::SaveAndReturn::closeRequest
        to closeRequestAfterReturningPlan, VerifyPlanReturnClosesRequest;
}
