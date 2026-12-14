package SysengApprovalEvidence {
    private import ScalarValues::*;

    part def ValidationFinding {
        doc /* Identifies a rule that failed and the model elements it affects. */
        attribute rule : String;
        attribute affectedElements : String[1..*] ordered;
    }

    part def DraftValidationEvent {
        doc /* A completed run of the applicable checks. Its sequence is
               the position in the same session record as the approval
               requests and workflow state observations. */
        attribute draftFingerprint : String;
        attribute sequence : Integer;
        attribute checksPassed : Boolean;
        part findings : ValidationFinding[*];
    }

    part def DraftApprovalState {
        doc /* Records approval availability and displayed findings for a
               draft at a specific position in the session record. */
        attribute draftFingerprint : String;
        attribute sequence : Integer;
        attribute approvalAvailable : Boolean;
        part displayedFindings : ValidationFinding[*];
    }

    part def DraftApprovalRequest {
        doc /* Records when the workflow requested approval and which draft
               fingerprint the request covered. */
        attribute draftFingerprint : String;
        attribute sequence : Integer;
    }
}

package SysengModelTypes {
    private import ScalarValues::String;

    item def ModelFile {
        doc /* A SysML source file and its path relative to the workspace. */
        attribute path : String;
        attribute contents : String;
    }

    item def ModelFileSet {
        doc /* The SysML files supplied together for resolution or validation. */
        item files : ModelFile[0..*];
    }

    item def ResolvedSysMLModel {
        doc /* The root namespaces and reflected facts of a resolved model. */
        ref rootNamespaces : KerML::Namespace[0..*];
        ref dependencyCandidates : KerML::Dependency[0..*] {
            doc /* Dependencies selected by the model resolution query. */
        }
        item textAnnotations : ResolvedTextAnnotation[0..*];
    }

    item def ResolvedTextAnnotation {
        doc /* A reflected text-valued metadata field. Names are relative
               to the submitted model roots for elements and fully qualified
               for metadata definitions. */
        attribute sourceElement : String;
        attribute metadataDefinition : String;
        attribute fieldName : String;
        attribute textValue : String;
    }

    item def FileChanges {
        doc /* The proposed edits and the workspace paths they affect. */
        attribute paths : String[1..*];
        attribute changeText : String;
    }
}

package SysengDesignTypes {
    private import ScalarValues::Boolean;
    private import ScalarValues::String;
    private import SysengApprovalEvidence::ValidationFinding;
    private import SysengModelTypes::ModelFileSet;

    item def DesignInput {
        doc /* A problem statement, an interview contribution or review
               feedback, with any supporting material. */
        attribute text : String[0..1];
        attribute supportingMaterialReferences : String[0..*];
    }

    item def ValidateCurrentStage {
        doc /* Requests checks on the current working draft. */
    }

    item def AdvanceDesignStage {
        doc /* Requests advancement in the current stage sequence. */
    }

    item def DesignStageStatus {
        doc /* Identifies the current stage and reports its status. */
        attribute stageName : String;
        attribute status : String;
    }

    item def EditAuthorisationResult {
        doc /* Reports whether the workspace authorised the proposed edit. */
        attribute allowed : Boolean;
        attribute reason : String[0..1];
    }

    item def ValidationFindings {
        doc /* Lists the failing rules and affected model elements. */
        part findings : ValidationFinding[0..*];
    }

    item def SimulationRequest {
        doc /* Selects the modelled scenario to simulate. */
        attribute scenarioName : String;
    }

    item def SimulationResult {
        doc /* Reports whether the simulation completed and what it showed. */
        attribute scenarioName : String;
        attribute completed : Boolean;
        attribute observations : String[0..*];
    }

    item def ValidatedDraft {
        doc /* Identifies the draft shown for approval and the fingerprint
               of the exact files that passed validation. */
        attribute draftId : String;
        attribute fingerprint : String;
        item draftFiles : ModelFileSet;
    }

    item def DraftApproval {
        doc /* Records the engineer's approval action for the displayed draft. */
        attribute draftId : String;
    }

    item def DraftFingerprintRequest {
        doc /* Identifies the stage files and their dependencies to fingerprint. */
        attribute paths : String[0..*];
    }

    item def ModelDiagnostic {
        doc /* A message from OpenSysML, with its severity and source location
               when available. */
        attribute severity : String;
        attribute text : String;
        attribute sourceLocation : String[0..1];
    }

    item def ModelDiagnostics {
        doc /* The diagnostics from one model runtime check. */
        item entries : ModelDiagnostic[0..*];
    }

    item def DesignRuleSelection {
        doc /* Identifies the design rules that apply to the check. */
        attribute ruleNames : String[0..*];
    }
}

package SysengPlanningTypes {
    private import ScalarValues::Boolean;
    private import ScalarValues::String;

    abstract item def PlanningCall {
        doc /* A call to start or continue an implementation planning request. */
    }

    item def NewPlanningCall :> PlanningCall {
        doc /* Starts a request for selected scenarios at a repository revision. */
        attribute modelRevision : String;
        attribute scenarioSelections : String[1..*];
    }

    item def PlanningFollowUp :> PlanningCall {
        doc /* Continues the caller's open request at its original revision. */
        attribute requestId : String;
        item corrections : ScenarioSelectionCorrection[0..*];
    }

    item def OpenPlanningOperation {
        doc /* Acquire the workspace's exclusive operation for an existing
               ID or allocate and acquire a fresh ID. */
        attribute existingRequestId : String[0..1];
    }

    item def ScenarioSelectionCorrection {
        doc /* Replaces an unresolved selection in the original request. */
        attribute unresolvedSelection : String;
        attribute replacementSelection : String;
    }

    item def ReadCurrentPlanningRules {
        doc /* Requests the engineer's current planning rules from the workspace. */
    }

    item def ConfiguredPlanningRule {
        doc /* A rule from the engineer's current planning configuration. */
        attribute content : String;
    }

    item def PrerequisiteLink {
        doc /* Links a model element to one of its prerequisites by name. */
        attribute dependent : String;
        attribute prerequisite : String;
    }

    item def ResolvedPlanningRule :> ConfiguredPlanningRule {
        doc /* The prerequisite links produced by resolving one configured rule. */
        item prerequisiteLinks : PrerequisiteLink[0..*];
    }

    item def ResolvedPlanningModel :> SysengModelTypes::ResolvedSysMLModel {
        doc /* A resolved model and the dependency declarations that serve as
               prerequisites, distinct from its other trace relationships. */
        ref declaredPrerequisites : KerML::Dependency[0..*];
    }

    item def PrerequisiteGraph {
        doc /* The fully qualified names of selected model elements and their
               prerequisites, with the directed links between them. */
        attribute elementNames : String[0..*];
        item links : PrerequisiteLink[0..*];
    }

    enum def PlanningOutcome {
        doc /* Identifies the result of a planning call. */
        enum plan;
        enum unresolvedSelections;
        enum configureRules;
        enum cycle;
        enum unavailableRevision;
        enum blockingModelGap;
        enum refused;
    }

    item def PlanningResponse {
        doc /* The response to one planning call. */
        attribute requestId : String;
        attribute outcome : PlanningOutcome;
        item details : PlanningResponseDetails;
    }

    item def PlanningResponseDetails {
        doc /* Populate only the details for the response outcome: plan
               for plan, unresolvedSelections for unresolvedSelections,
               cycle for cycle, unavailableModelRevision for
               unavailableRevision, blockingGaps for blockingModelGap,
               and outcomeMessage for configureRules or refused. */
        item plan : ImplementationPlan[0..1];
        attribute unresolvedSelections : String[0..*];
        attribute cycle : String[0..*] ordered nonunique;
        attribute unavailableModelRevision : String[0..1];
        attribute blockingGaps : String[0..*] ordered;
        attribute outcomeMessage : String[0..1];
    }

    item def PlanningRecord {
        doc /* The request state kept in the repository workspace. The
               caller ID comes from the call. A saved plan remains
               available under the request ID after closure. */
        attribute requestId : String;
        attribute callerId : String;
        attribute modelRevision : String;
        attribute scenarioSelections : String[1..*];
        attribute unresolvedSelections : String[0..*];
        attribute closed : Boolean;
        item plan : ImplementationPlan[0..1];
    }

    item def ImplementationPlan {
        doc /* The tasks for the selected scenarios and their prerequisites,
               in dependency order. */
        item tasks : ImplementationTask[1..*] ordered;
    }

    item def ImplementationTask {
        doc /* Identifies a task by its source model element and lists the
               prerequisite tasks by their source elements. A scenario
               task describes its outcome and references the relevant
               model elements and verification cases. */
        attribute sourceElement : String;
        attribute prerequisites : String[0..*];
        attribute observableOutcome : String[0..1];
        attribute actions : String[0..*];
        attribute components : String[0..*];
        attribute interfaces : String[0..*];
        attribute verificationCases : String[0..*];
        attribute gapNotes : String[0..*] ordered;
    }
}
