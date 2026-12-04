package SysengEngineerReviewInterfaces {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengUC06Evidence::*;
    private import SysengUC07Lifecycle::CompletedReview;
    private import SysengUC08Exercise::ScenarioRequest;
    private import SysengUC08Lifecycle::ExerciseResult;

    item def InvestigateFeature :> EngineerCall, InvestigationRequest {
        doc /* Selects a model and a feature with any observed symptoms.
               The repository selection is optional for available code evidence. */
        item model : ModelSelection;
        item repository : SnapshotSelection[0..1];
    }

    item def InvestigationReply :> WorkflowReply {
        doc /* Returns a clarification or the available actions, expected
               outcomes, links, supported symptom comparisons and gaps. */
        attribute clarification : String[0..1];
        item context : InvestigationContext[0..1];
    }

    item def ReviewDesign :> EngineerCall {
        doc /* Selects the pinned model for standalone review. */
        item model : ModelSelection;
    }

    item def DesignReviewReply :> WorkflowReply, CompletedReview {
        doc /* Returns review material with its gaps, or the model blocker. */
    }

    item def ExerciseScenario :> EngineerCall, ScenarioRequest {
        doc /* Selects the pinned model key and scenario, with ordered
               supplied inputs. The runner observes start and execution. */
    }

    enum def ScenarioOutcome {
        doc /* The terminal scenario exercise states. */
        enum blockedBeforeStart;
        enum completed;
        enum interrupted;
    }

    item def ScenarioExerciseReply :> WorkflowReply, ExerciseResult {
        doc /* Reports the terminal outcome and any supported observations,
               including observations captured before interruption. */
        attribute outcome : ScenarioOutcome;
    }
}
