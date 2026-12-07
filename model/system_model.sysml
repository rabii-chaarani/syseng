package SysengModel {
    doc /* SysML v2 model for syseng. It records the approved needs, use
           cases, requirements, verification plans. */

    public import SysengSystem;
    public import SysengStakeholders;
    public import SysengNeeds;
    public import SysengUC01;
    public import SysengUC01Workflow;
    public import SysengUC02;
    public import SysengUC02Workflow;
    public import SysengUC02Lifecycle;
    public import SysengUC03;
    public import SysengUC03Workflow;
    public import SysengUC03Lifecycle;
    public import SysengUC04;
    public import SysengUC04Workflow;
    public import SysengUC04Lifecycle;
    public import SysengUC05;
    public import SysengUC05Workflow;
    public import SysengUC05Lifecycle;
    public import SysengUC06;
    public import SysengUC06Workflow;
    public import SysengUC06Lifecycle;
    public import SysengUC07;
    public import SysengUC07Workflow;
    public import SysengUC07Lifecycle;
    public import SysengUC08;
    public import SysengUC08Workflow;
    public import SysengUC08Lifecycle;
    public import SysengUC09;
    public import SysengUC09Workflow;
    public import SysengUC09Lifecycle;
    public import SysengUC10;
    public import SysengUC10Workflow;
    public import SysengUC10Lifecycle;
    public import SysengUC11;
    public import SysengUC11Workflow;
    public import SysengUC11Lifecycle;
    public import SysengUC12;
    public import SysengUC12Workflow;
    public import SysengUC12Lifecycle;
    public import SysengUC13;
    public import SysengUC13Workflow;
    public import SysengUC13Lifecycle;
    public import SysengUC14;
    public import SysengUC14Workflow;
    public import SysengUC14Lifecycle;
    public import SysengUC15;
    public import SysengUC15Workflow;
    public import SysengUC15Lifecycle;
    public import SysengSystemRequirements;
    public import SysengUC01Verification;
    public import SysengUC02Verification;
    public import SysengUC03Verification;
    public import SysengUC04Verification;
    public import SysengUC05Verification;
    public import SysengUC06Verification;
    public import SysengUC07Verification;
    public import SysengUC08Verification;
    public import SysengUC09Verification;
    public import SysengUC10Verification;
    public import SysengUC11Verification;
    public import SysengUC12Verification;
    public import SysengUC13Verification;
    public import SysengUC14Verification;
    public import SysengUC15Verification;

    private import SysengUC01Requirements::*;

    assert satisfy startFromAProblemStatement by SysengUC01Workflow::syseng;
    assert satisfy captureMinimumNeedsInformation by SysengUC01Workflow::syseng;
    assert satisfy buildLaterDraftsFromApprovedDecisions by SysengUC01Workflow::syseng;
    assert satisfy guideTheStageSequence by SysengUC01Workflow::syseng;
    assert satisfy validateBeforeRequestingStageApproval by SysengUC01Workflow::syseng;
    assert satisfy bindApprovalToTheReviewedDraft by SysengUC01Workflow::syseng;
    assert satisfy respondToWithheldApproval by SysengUC01Workflow::syseng;
    assert satisfy reassessDependentStages by SysengUC01Workflow::syseng;
    assert satisfy simulateAtFinalValidationOrOnRequest by SysengUC01Workflow::syseng;
    assert satisfy completeWithAValidatedModel by SysengUC01Workflow::syseng;
    assert satisfy enforceAgentEditAuthorisation by SysengUC01Workflow::syseng;

    private import SysengUC02Requirements::*;
    assert satisfy generateImplementationPlanFromSelectedScenarios by SysengUC02Workflow::syseng;
    assert satisfy respondToAgentPlanningCalls by SysengUC02Workflow::syseng;
    assert satisfy handleUnresolvedScenarioSelections by SysengUC02Workflow::syseng;
    assert satisfy reportUnresolvedPlanningRules by SysengUC02Workflow::syseng;
    assert satisfy rejectCyclicPrerequisites by SysengUC02Workflow::syseng;
    assert satisfy limitPlanToSelectedScenarios by SysengUC02Workflow::syseng;
    assert satisfy describeScenarioTasks by SysengUC02Workflow::syseng;
    assert satisfy orderPlanByPrerequisites by SysengUC02Workflow::syseng;
    assert satisfy produceDeterministicPlan by SysengUC02Workflow::syseng;
    assert satisfy saveCompletedRequestAndPlan by SysengUC02Workflow::syseng;
    assert satisfy closeRequestAfterReturningPlan by SysengUC02Workflow::syseng;

    private import SysengUC11Requirements::*;
    assert satisfy returnTestSelectionsForSubmittedChange by SysengUC11Workflow::syseng;
    assert satisfy reportTestSelectionGaps by SysengUC11Workflow::syseng;

    private import SysengUC03Requirements::*;
    assert satisfy returnModelDerivedComponentStructure by SysengUC03Workflow::syseng;
    assert satisfy reportBlockedStructureGeneration by SysengUC03Workflow::syseng;
    assert satisfy preserveModelAndRepositoryDuringGeneration by SysengUC03Workflow::syseng;
    assert satisfy evaluateRetryAsNewRequest by SysengUC03Workflow::syseng;

    private import SysengUC08Requirements::*;
    assert satisfy executeSelectedModelScenario by SysengUC08WorkflowTraces::syseng;
    assert satisfy reportBlockedScenarioExecution by SysengUC08WorkflowTraces::syseng;
    assert satisfy reportInterruptedScenarioExecution by SysengUC08WorkflowTraces::syseng;

    private import SysengUC07Requirements::*;
    assert satisfy presentExistingDesignAndReviewCriteria by SysengUC07Workflow::syseng;
    assert satisfy reportDesignReviewBlockersAndGaps by SysengUC07Workflow::syseng;

    private import SysengUC04Requirements::*;
    assert satisfy returnModelDerivedRepositoryScaffold by SysengUC04Workflow::syseng;
    assert satisfy reportBlockedRepositoryScaffold by SysengUC04Workflow::syseng;
    private import SysengUC06Requirements::*;
    assert satisfy returnContextForResolvedFailingFeature by SysengUC06Workflow::syseng;
    assert satisfy reportFeatureSelectionOrEvidenceGaps by SysengUC06Workflow::syseng;
    private import SysengUC12Requirements::*;
    assert satisfy returnEvidenceBasedChangeImpact by SysengUC12Workflow::syseng;
    assert satisfy reportUnresolvedChangeImpact by SysengUC12Workflow::syseng;

    private import SysengUC13Requirements::*;
    assert satisfy returnExactEditTargetsAndLocations by SysengUC13Workflow::syseng;
    assert satisfy indicateIncompleteEditTargets by SysengUC13Workflow::syseng;

    private import SysengUC14Requirements::*;
    assert satisfy returnScopedImplementationEvidence by SysengUC14Workflow::syseng;
    assert satisfy reportBlockedCodebaseExamination by SysengUC14Workflow::syseng;
    assert satisfy reportIncompleteImplementationEvidence by SysengUC14Workflow::syseng;
    assert satisfy validateSubmittedCodebaseModelDraft by SysengUC14Workflow::syseng;

    private import SysengUC05Requirements::*;
    assert satisfy returnSourceCodeSupportedByTheModel by SysengUC05Workflow::syseng;
    assert satisfy reportModelGapsBlockingCodeGeneration by SysengUC05Workflow::syseng;
    assert satisfy reportUnusableCodeGenerationInputs by SysengUC05Workflow::syseng;

    private import SysengUC09Requirements::*;
    assert satisfy returnEstablishedFunctionActionCorrespondences by SysengUC09Workflow::syseng;
    assert satisfy reportUnresolvedTraceSelectionOrMissingLinks by SysengUC09Workflow::syseng;
    private import SysengUC10Requirements::*;
    assert satisfy runExecutableCheckForLinkedBehaviour by SysengUC10Workflow::syseng;
    assert satisfy returnConclusiveImplementationVerificationEvidence by SysengUC10Workflow::syseng;
    assert satisfy reportInconclusiveImplementationVerification by SysengUC10Workflow::syseng;
    private import SysengUC15Requirements::*;
    assert satisfy enforceToolAndWorkflowCheck by SysengUC15WorkflowTraces::syseng;
    assert satisfy blockAndExplainAttemptedBypass by SysengUC15WorkflowTraces::syseng;
    assert satisfy blockWhenWorkflowOrToolIsUnavailable by SysengUC15WorkflowTraces::syseng;
    assert satisfy reevaluateRetryAgainstCurrentConditions by SysengUC15WorkflowTraces::syseng;
}
