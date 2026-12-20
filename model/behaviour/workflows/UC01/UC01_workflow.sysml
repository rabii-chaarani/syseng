package SysengUC01Workflow {
    private import SysengSystem::Syseng;
    private import SysengUC01::DesignANewSystem;
    private import SysengUC01Verification::*;
    private import SysengUC01ScenarioAgreement::CaptureEarlyScenarioAgreement;

    public import SysengUC01Drafts::*;
    public import SysengUC01Capture::*;
    public import SysengUC01Edit::*;
    public import SysengUC01Stage::UC01StageWorkPlan;
    public import SysengUC01Checks::*;
    public import SysengUC01Approve::*;
    public import SysengUC01Review::*;
    public import SysengUC01Reassessment::*;
    public import SysengUC01Feedback::*;
    public import SysengUC01ReviewSequence::*;
    public import SysengUC01Simulation::*;
    public import SysengUC01EarlySimulation::RunRequestedEarlySimulation;
    public import SysengUC01SimulationBatch::*;
    public import SysengUC01FinalContract::*;
    public import SysengUC01Final::*;
    public import SysengUC01Orchestration::UC01DesignRequest;
    public import SysengUC01Orchestration::UC01DesignResult;
    private import SysengUC01Orchestration::RunUC01Workflow;

    action def DesignNewSystemWorkflow {
        doc /* The Syseng behaviour for UC01, using one ordered work transcript. */
        in item request : UC01DesignRequest;
        out item designResult : UC01DesignResult;

        first start;
        then action runWorkflow : RunUC01Workflow {
            in item :>> designRequest = request;
        }
        then action returnEvidence {
            assign designResult := runWorkflow.designResult;
        }
        then done;
    }

    part syseng : Syseng {
        doc /* Implements the UC01 workflow for the system requirement subject. */
        perform action design : DesignNewSystemWorkflow;
        perform action earlySimulation : RunRequestedEarlySimulation;
    }

    dependency workflowUseCaseTrace from DesignNewSystemWorkflow to DesignANewSystem;
    dependency needsInterviewVerification from CaptureNeeds
        to VerifyNeedsInterviewStarts, VerifyNeedsInformationCapture;
    dependency laterInputVerification from ReviewCurrentStage to VerifyUseOfApprovedDecisions;
    dependency stageOrderVerification from SelectStageOrder, ReviewStageSequence to VerifyStageSequence;
    dependency editAuthorizationVerification from PrepareAgentEdit, ReviewCurrentStage to VerifyAgentEditAuthorisation;
    dependency validationVerification from ValidateDraftForReview to VerifyValidationBeforeApproval;
    dependency approvalVerification from AcceptStageApproval, ReviewCurrentStage to VerifyApprovalOfTheExactDraft;
    dependency withheldApprovalVerification from RespondToWithheldApproval, ReviewStageSequence to VerifyResponseToWithheldApproval;
    dependency reassessmentVerification from ReassessDependentDrafts, ReviewStageSequence to VerifyReassessmentOfDependentStages;
    dependency earlyAndFinalSimulationVerification from CaptureEarlyScenarioAgreement, RunRequestedEarlySimulation,
        RunEarlySimulation, ExecuteAgreedScenarios
        to VerifySimulationTiming;
    dependency completionVerification from EvaluateFinalValidation to VerifyCompletionConditions;
    dependency workflowEndToEndVerification from DesignNewSystemWorkflow to VerifyTheCompleteDesignWorkflow;
}
