package ApprovalChecks {
    private import ScalarValues::*;
    private import SysengUC01WorkspaceOrder::*;
    private import SysengUC01ProjectReview::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01CompletionOrder::*;
    private import SysengWorkflowContracts::*;

    item engineer : AuthenticatedCaller {
        attribute :>> role = CallerRole::engineer;
        attribute :>> principalId = "owner";
        attribute :>> projectId = "project";
    }
    item agent : AuthenticatedCaller {
        attribute :>> role = CallerRole::agent;
        attribute :>> principalId = "agent";
        attribute :>> projectId = "project";
    }
    attribute points : String[*] ordered = ("Needs", "Use cases", "Architecture", "Scenario agreement", "Final validation");

    attribute beforeOrder : String[*] ordered = ("Needs", "Use cases", "Requirements", "Verification cases");
    attribute beforePlan : String[*] ordered = (beforeOrder, "Workflow order", "Model workflow state machine",
        "Architecture", "Interfaces", "Tech Stack proposal for Architecture", "Focused analysis case",
        "Completed verification cases", "Scenario agreement", "Final validation");
    action routes {
        out attribute humanDefault : Boolean;
        out attribute autoNeeds : Boolean;
        out attribute autoUses : Boolean;
        out attribute autoLater : Boolean;
        out attribute customOnly : Boolean;
        out attribute customOther : Boolean;
        out attribute none : Boolean;
        out attribute scenarioOnly : Boolean;
        out attribute noFinal : Boolean;
        out attribute finalOnly : Boolean;
        out attribute noScenario : Boolean;
        out attribute failed : Boolean;
        out attribute stale : Boolean;
        out attribute changed : Boolean;
        out attribute unknown : Boolean;
        out attribute unauthorised : Boolean;
        out attribute outsideScope : Boolean;
        out attribute missingPolicy : Boolean;
        out attribute incomplete : Boolean;
        out attribute badSelection : Boolean;
        out attribute reopen : Boolean;
        out attribute preserve : Boolean;
        out attribute shortSchedule : Boolean;
        out attribute noEnd : Boolean;
        out attribute wrongOrder : Boolean;
        out attribute duplicate : Boolean;
        out attribute freeze : Boolean;
        out attribute awaitHuman : Boolean;
        out attribute awaitAuto : Boolean;
        out attribute humanRun : Boolean;
        out attribute autoRun : Boolean;
        out attribute rejectEarly : Boolean;
        out attribute badAssembly : Boolean;
        out attribute badTerms : Boolean;
        out attribute failedRun : Boolean;
        out attribute staleFinal : Boolean;
        out attribute manualEnd : Boolean;
        out attribute autoEnd : Boolean;
        out attribute noApprovals : Boolean;
        out attribute fullSchedule : Boolean;
        out attribute outOfOrder : Boolean;
        out attribute requireOrder : Boolean;
        out attribute approvedOrder : Boolean;
        out attribute wrongInput : Boolean;
        out attribute staleModel : Boolean;
        out attribute planReady : Boolean;
        out attribute stalePlan : Boolean;
        out attribute noPermission : Boolean;
        out attribute authorised : Boolean;
        out attribute failedTests : Boolean;
        out attribute staleTests : Boolean;
        out attribute tested : Boolean;
        first start;
        then action evaluate {
            assign humanDefault := RequiresReview(ReviewPreset::human, (), "Architecture");
            assign autoNeeds := RequiresReview(ReviewPreset::autonomous, (), "Needs");
            assign autoUses := RequiresReview(ReviewPreset::autonomous, (), "Use cases");
            assign autoLater := not RequiresReview(ReviewPreset::autonomous, (), "Architecture");
            assign customOnly := RequiresReview(ReviewPreset::custom, "Architecture", "Architecture");
            assign customOther := not RequiresReview(ReviewPreset::custom, "Architecture", "Needs");
            assign none := RouteDecision(ReviewPreset::custom, (), points, "Needs", "v1", "v1", true, UC01Outcome::accepted) == DecisionRoute::automatic;
            assign scenarioOnly := RequiresReview(ReviewPreset::custom, "Scenario agreement", "Scenario agreement");
            assign noFinal := not RequiresReview(ReviewPreset::custom, "Scenario agreement", "Final validation");
            assign finalOnly := RequiresReview(ReviewPreset::custom, "Final validation", "Final validation");
            assign noScenario := not RequiresReview(ReviewPreset::custom, "Final validation", "Scenario agreement");
            assign failed := RouteDecision(ReviewPreset::custom, (), points, "Needs", "v1", "v1", true, UC01Outcome::failed) == DecisionRoute::blocked;
            assign stale := RouteDecision(ReviewPreset::human, (), points, "Needs", "v1", "v1", true, UC01Outcome::blocked) == DecisionRoute::blocked;
            assign changed := RouteDecision(ReviewPreset::custom, (), points, "Needs", "v1", "v2", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign unknown := RouteDecision(ReviewPreset::custom, (), points, "Other", "v1", "v1", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign unauthorised := not MaySetApprovals(agent, "project") and MaySetApprovals(engineer, "project") and not MaySetApprovals(engineer, "other");
            assign outsideScope := RouteDecision(ReviewPreset::custom, (), points, "Needs", "v1", "v1", false, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign missingPolicy := RouteDecision(ReviewPreset::custom, (), points, "Needs", "", "", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign incomplete := RouteDecision(ReviewPreset::autonomous, (), points, "Architecture", "v1", "v1", true, UC01Outcome::unavailable) == DecisionRoute::blocked;
            assign badSelection := RouteDecision(ReviewPreset::custom, "Unknown", points, "Needs", "v1", "v1", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign reopen := RouteDecision(ReviewPreset::custom, "Architecture", points, "Architecture", "v2", "v2", true, UC01Outcome::accepted) == DecisionRoute::humanReview;
            assign preserve := RouteDecision(ReviewPreset::custom, "Architecture", points, "Needs", "v2", "v2", true, UC01Outcome::accepted) == DecisionRoute::automatic;
            assign shortSchedule := RouteDecision(ReviewPreset::autonomous, (), "Architecture", "Architecture", "v1", "v1", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign noEnd := RouteDecision(ReviewPreset::human, (), ("Needs", "Use cases", "Architecture", "Scenario agreement"), "Needs", "v1", "v1", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign wrongOrder := RouteDecision(ReviewPreset::custom, (), ("Use cases", "Needs", "Scenario agreement", "Final validation"), "Use cases", "v1", "v1", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign duplicate := RouteDecision(ReviewPreset::custom, ("Architecture", "Architecture"), points, "Needs", "v1", "v1", true, UC01Outcome::accepted) == DecisionRoute::blocked;
            assign freeze := NextCompletionStep(DecisionRoute::humanReview, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::notRequested, false, false,
                UC01Outcome::notRequested, UC01Outcome::notRequested) == CompletionStep::fixTerms;
            assign awaitHuman := NextCompletionStep(DecisionRoute::humanReview, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::accepted, false, true,
                UC01Outcome::notRequested, UC01Outcome::notRequested) == CompletionStep::reviewScenarios;
            assign awaitAuto := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::humanReview,
                UC01Outcome::accepted, UC01Outcome::accepted, true, false,
                UC01Outcome::notRequested, UC01Outcome::notRequested) == CompletionStep::recordScenarios;
            assign humanRun := NextCompletionStep(DecisionRoute::humanReview, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::accepted, true, false,
                UC01Outcome::notRequested, UC01Outcome::notRequested) == CompletionStep::simulate;
            assign autoRun := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::humanReview,
                UC01Outcome::accepted, UC01Outcome::accepted, false, true,
                UC01Outcome::notRequested, UC01Outcome::notRequested) == CompletionStep::simulate;
            assign rejectEarly := NextCompletionStep(DecisionRoute::humanReview, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::accepted, false, true,
                UC01Outcome::accepted, UC01Outcome::accepted) == CompletionStep::blocked;
            assign badAssembly := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::automatic,
                UC01Outcome::failed, UC01Outcome::accepted, false, true,
                UC01Outcome::accepted, UC01Outcome::accepted) == CompletionStep::blocked;
            assign badTerms := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::unavailable, false, true,
                UC01Outcome::accepted, UC01Outcome::accepted) == CompletionStep::blocked;
            assign failedRun := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::accepted, false, true,
                UC01Outcome::failed, UC01Outcome::accepted) == CompletionStep::blocked;
            assign staleFinal := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::accepted, false, true,
                UC01Outcome::accepted, UC01Outcome::blocked) == CompletionStep::blocked;
            assign manualEnd := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::humanReview,
                UC01Outcome::accepted, UC01Outcome::accepted, false, true,
                UC01Outcome::accepted, UC01Outcome::accepted) == CompletionStep::reviewFinal;
            assign autoEnd := NextCompletionStep(DecisionRoute::humanReview, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::accepted, true, false,
                UC01Outcome::accepted, UC01Outcome::accepted) == CompletionStep::recordFinal;
            assign noApprovals := NextCompletionStep(DecisionRoute::automatic, DecisionRoute::automatic,
                UC01Outcome::accepted, UC01Outcome::accepted, false, true,
                UC01Outcome::accepted, UC01Outcome::accepted) == CompletionStep::recordFinal;
            assign fullSchedule := ValidReviewOrder(workspacePoints);
            assign outOfOrder := not ValidReviewOrder((beforePlan,"Implementation","Planning Implementation"));
            assign requireOrder := not StageReady("Model workflow state machine", beforeOrder, false, false, false);
            assign approvedOrder := StageReady("Model workflow state machine", (beforeOrder,"Workflow order"), false, false, false);
            assign wrongInput := not StageReady("Model workflow state machine", (beforeOrder,"Wrong stage"), false, false, false);
            assign staleModel := not StageReady("Planning Implementation",beforePlan,false,false,false);
            assign planReady := StageReady("Planning Implementation",beforePlan,true,false,false);
            assign stalePlan := not StageReady("Implementation",(beforePlan,"Planning Implementation"),true,false,true);
            assign noPermission := not StageReady("Implementation",(beforePlan,"Planning Implementation"),true,true,false);
            assign authorised := StageReady("Implementation",(beforePlan,"Planning Implementation"),true,true,true);
            assign failedTests := not ImplementationComplete(true,"r2","r2",UC01Outcome::failed);
            assign staleTests := not ImplementationComplete(true,"r1","r2",UC01Outcome::accepted);
            assign tested := ImplementationComplete(true,"r2","r2",UC01Outcome::accepted);
        } then done;
    }
}
