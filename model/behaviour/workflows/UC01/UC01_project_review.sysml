package SysengUC01ProjectReview {
    doc /* UC01 captures the engineer's problem. UC14 first examines a read-only
           snapshot and carries its citations, scope and gaps into the same
           review sequence. UC09 is available throughout without advancing it.

           For each scheduled draft, validate its revision and inputs, then
           route the decision. Before committing, repeat the route with the
           current policy and evidence. Only the protected reviewer may
           settle humanReview. Store automatic decisions separately. A blocked
           route preserves the prior decision history and reports the cause.

           After assembly checks, freeze inputs and independent expected
           outcomes for the exact assembly. Route scenario agreement. Wait
           for every current agreement or automatic record before execution. Route final acceptance
           only after trace, design and simulation checks pass for that
           assembly. A changed selection retires pending offers and reopens
           automatic decisions now requiring review and their dependants. */
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01Ledger::DistinctText;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;

    enum def ReviewPreset {
        doc /* New projects use human. Only an explicit custom choice may
               select no points. Presets derive their points from the schedule. */
        enum human;
        enum autonomous;
        enum custom;
    }

    enum def DecisionRoute {
        doc /* Permitted next step for a single checked decision. */
        enum blocked;
        enum humanReview;
        enum automatic;
    }

    calc def MaySetApprovals {
        doc /* The authenticated channel supplies the caller, never the draft. */
        in ref caller : AuthenticatedCaller;
        in attribute projectId : String;
        return attribute allowed : Boolean =
            caller.role == CallerRole::engineer and caller.principalId != "" and
            projectId != "" and caller.projectId == projectId;
    }

    calc def RequiresReview {
        doc /* Resolve one point in a validated project selection. */
        in attribute preset : ReviewPreset;
        in attribute selected : String[*] ordered nonunique;
        in attribute point : String;
        return attribute needed : Boolean =
            if preset == ReviewPreset::custom ? selected->includes(point) else
            if preset == ReviewPreset::autonomous ? (point == "Needs" or point == "Use cases")
            else true;
    }

    calc def ValidReviewOrder {
        doc /* Reject omitted, repeated or misplaced decision points before
               selecting the authority for a project stage. */
        in attribute schedule : String[1..*] ordered nonunique;
        attribute count : Integer = schedule->size();
        return attribute valid : Boolean =
            if count == 15 and schedule->includes("Planning Implementation") ?
                (schedule == SysengUC01WorkspaceOrder::workspacePoints) else
            if count < 4 or schedule->includes("Implementation") or
               schedule->includes("Planning Implementation") ? false else
            DistinctText(schedule) and schedule#(1) == "Needs" and
            schedule#(2) == "Use cases" and
            schedule#(count - 1) == "Scenario agreement" and
            schedule#(count) == "Final validation";
    }

    calc def RouteDecision {
        doc /* Design Control supplies the current authorised schedule including
               scenario agreement and final validation. The outcome is from
               the checks for the exact revision and inputs at this point. */
        in attribute preset : ReviewPreset;
        in attribute selected : String[*] ordered nonunique;
        in attribute schedule : String[1..*] ordered nonunique;
        in attribute point : String;
        in attribute observedPolicy : String;
        in attribute currentPolicy : String;
        in attribute withinScope : Boolean;
        in attribute outcome : UC01Outcome;
        return attribute route : DecisionRoute =
            if not withinScope or outcome != UC01Outcome::accepted or
               currentPolicy == "" or observedPolicy != currentPolicy or
               not ValidReviewOrder(schedule) or not schedule->includes(point) or
               not DistinctText(selected) or
               (preset != ReviewPreset::custom and not selected->isEmpty()) or
               not selected->forAll { in choice : String; schedule->includes(choice) }
            ? DecisionRoute::blocked else
            if RequiresReview(preset, selected, point) ? DecisionRoute::humanReview
            else DecisionRoute::automatic;
    }

    dependency starts from RouteDecision to SysengUC01Workflow::DesignNewSystemWorkflow,
        SysengUC14Workflow::ModelExistingCodebaseWorkflow;
    dependency traceView from RouteDecision to SysengUC09Workflow::TraceSelectionWorkflow;
    dependency selectionVerification from MaySetApprovals, RequiresReview
        to SysengUC01Verification::VerifyStageSequence;
    dependency routingVerification from RouteDecision
        to SysengUC01Verification::VerifyApprovalOfTheExactDraft,
           SysengUC01Verification::VerifyReassessmentOfDependentStages,
           SysengUC01Verification::VerifySimulationTiming,
           SysengUC01Verification::VerifyCompletionConditions;
}
