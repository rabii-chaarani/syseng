package Fixture {
private import ScalarValues::*;
private import SequenceFunctions::*;
private import SysengPlanningTypes::*;
private import SysengUC02Attempt::*;
private import SysengUC02Dispatch::*;
[[revisions]]
item stale : RequestEvidence = new RequestEvidence(requestId="wrong", callerId="alien", modelRevision="new", scenarioSelections="Review", unresolvedSelections=(), closed=true, plan=(), rulesUsed=());
part r { exhibit state life : SysengUC02Lifecycle::UC02RequestLifecycle; }
part s { exhibit state life : SysengUC02Lifecycle::UC02RequestLifecycle; }
action drive {
out attribute observed0 : Boolean = false;
out attribute observed1 : Boolean = false;
out attribute observed2 : Boolean = false;
out attribute observed3 : Boolean = false;
out attribute observed4 : Boolean = false;
out attribute observed5 : Boolean = false;
out attribute observed6 : Boolean = false;
out attribute observed7 : Boolean = false;
out attribute observed8 : Boolean = false;
out attribute observed9 : Boolean = false;
out attribute observed10 : Boolean = false;
out attribute observed11 : Boolean = false;
out attribute observed12 : Boolean = false;
out attribute observed13 : Boolean = false;
out attribute observed14 : Boolean = false;
out attribute observed15 : Boolean = false;
out attribute observed16 : Boolean = false;
out attribute observed17 : Boolean = false;
out attribute observed18 : Boolean = false;
out attribute observed19 : Boolean = false;
out attribute observed20 : Boolean = false;
out attribute observed21 : Boolean = false;
out attribute observed22 : Boolean = false;
out attribute observed23 : Boolean = false;
out attribute observed24 : Boolean = false;
out attribute observed25 : Boolean = false;
out attribute observed26 : Boolean = false;
out attribute observed27 : Boolean = false;
out attribute observed28 : Boolean = false;
out attribute observed29 : Boolean = false;
out attribute observed30 : Boolean = false;
out attribute observed31 : Boolean = false;
out attribute observed32 : Boolean = false;
out attribute observed33 : Boolean = false;
out attribute observed34 : Boolean = false;
out attribute observed35 : Boolean = false;
out attribute observed36 : Boolean = false;
out attribute observed37 : Boolean = false;
out attribute observed38 : Boolean = false;
out attribute observed39 : Boolean = false;
out attribute observed40 : Boolean = false;
out attribute observed41 : Boolean = false;
out attribute observed42 : Boolean = false;
out attribute observed43 : Boolean = false;
out attribute observed44 : Boolean = false;
out attribute observed45 : Boolean = false;
out attribute observed46 : Boolean = false;
out attribute observed47 : Boolean = false;
out attribute observed48 : Boolean = false;
out attribute observed49 : Boolean = false;
out attribute observed50 : Boolean = false;
out attribute observed51 : Boolean = false;
out attribute observed52 : Boolean = false;
out attribute observed53 : Boolean = false;
out attribute observed54 : Boolean = false;
out attribute observed55 : Boolean = false;
out attribute observed56 : Boolean = false;
out attribute observed57 : Boolean = false;
out item retainedAtFailure : ImplementationPlan[0..1] = ();
out attribute observed58 : Boolean = false;
out attribute observed59 : Boolean = false;
out attribute observed60 : Boolean = false;
out attribute observed61 : Boolean = false;
out attribute observed62 : Boolean = false;
out attribute observed63 : Boolean = false;
out attribute observed64 : Boolean = false;
out attribute observed65 : Boolean = false;
out attribute observed66 : Boolean = false;
out attribute observed67 : Boolean = false;
out attribute observed68 : Boolean = false;
out attribute observed69 : Boolean = false;
out attribute observed70 : Boolean = false;
out attribute observed71 : Boolean = false;
out attribute observed72 : Boolean = false;
out attribute observed73 : Boolean = false;
out attribute observed74 : Boolean = false;
out attribute observed75 : Boolean = false;
out attribute observed76 : Boolean = false;
out attribute observed77 : Boolean = false;
out attribute observed78 : Boolean = false;
out attribute observed79 : Boolean = false;
out attribute observed80 : Boolean = false;
out attribute observed81 : Boolean = false;
out attribute observed82 : Boolean = false;
out attribute observed83 : Boolean = false;
out attribute observed84 : Boolean = false;
out attribute observed85 : Boolean = false;
out attribute observed86 : Boolean = false;
out attribute observed87 : Boolean = false;
out attribute observed88 : Boolean = false;
out attribute observed89 : Boolean = false;
out attribute observed90 : Boolean = false;
out attribute observed91 : Boolean = false;
out attribute observed92 : Boolean = false;
out attribute observed93 : Boolean = false;
out attribute observed94 : Boolean = false;
out attribute observed95 : Boolean = false;
out attribute observed96 : Boolean = false;
first start;
then send new ContinuePlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "unknown", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed0 := r.life.latestReply.outcome == "refused"; assign observed1 := r.life.latestReply.recipient == "agent"; assign observed2 := r.life.latestReply.requestId == "unknown"; assign observed3 := r.life.latestReply.returnedPlan->isEmpty(); assign observed4 := r.life.latestReply.record->isEmpty(); assign observed5 := r.life.lastAccepted->isEmpty(); }
then send new StartPlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "R", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), modelRevision = "old", scenarioSelections = ("Report", "X")) to r;
then accept after 1 [SI::s];
then action { assign observed6 := r.life.latestReply.outcome == "unresolvedSelections"; assign observed7 := r.life.latestReply.recipient == "agent"; assign observed8 := r.life.latestReply.requestId == "R"; assign observed9 := r.life.latestReply.returnedPlan->isEmpty(); assign observed10 := r.life.lastAccepted.record.callerId == "agent"; assign observed11 := r.life.lastAccepted.record.requestId == "R"; assign observed12 := r.life.lastAccepted.record.modelRevision == "old"; assign observed13 := r.life.lastAccepted.record.closed == false; assign observed14 := r.life.latestReply.details == "X"; }
then send new ContinuePlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed15 := r.life.latestReply.outcome == "refused"; assign observed16 := r.life.latestReply.recipient == "engineer"; assign observed17 := r.life.latestReply.requestId == "R"; assign observed18 := r.life.latestReply.returnedPlan->isEmpty(); assign observed19 := r.life.latestReply.record->isEmpty(); assign observed20 := r.life.lastAccepted.record.callerId == "agent"; assign observed21 := r.life.lastAccepted.record.requestId == "R"; assign observed22 := r.life.lastAccepted.record.modelRevision == "old"; assign observed23 := r.life.lastAccepted.record.closed == false; assign observed24 := r.life.lastAccepted.record.unresolvedSelections == "X"; }
then send new ContinuePlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (), resolvedRules = (), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = (new ScenarioSelectionCorrection(unresolvedSelection = "X", replacementSelection = "Review"))) to r;
then accept after 1 [SI::s];
then action { assign observed25 := r.life.latestReply.outcome == "configureRules"; assign observed26 := r.life.latestReply.recipient == "agent"; assign observed27 := r.life.latestReply.requestId == "R"; assign observed28 := r.life.latestReply.returnedPlan->isEmpty(); assign observed29 := r.life.lastAccepted.record.callerId == "agent"; assign observed30 := r.life.lastAccepted.record.requestId == "R"; assign observed31 := r.life.lastAccepted.record.modelRevision == "old"; assign observed32 := r.life.lastAccepted.record.closed == false; }
then send new ContinuePlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "other", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed33 := r.life.latestReply.outcome == "refused"; assign observed34 := r.life.latestReply.recipient == "agent"; assign observed35 := r.life.latestReply.requestId == "other"; assign observed36 := r.life.latestReply.returnedPlan->isEmpty(); assign observed37 := r.life.latestReply.record->isEmpty(); assign observed38 := r.life.lastAccepted.record.callerId == "agent"; assign observed39 := r.life.lastAccepted.record.requestId == "R"; assign observed40 := r.life.lastAccepted.record.modelRevision == "old"; assign observed41 := r.life.lastAccepted.record.closed == false; }
then send new ContinuePlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ConfiguredPlanningRule(content = "broken")), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = "broken rule", saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed42 := r.life.latestReply.outcome == "ruleBlocker"; assign observed43 := r.life.latestReply.recipient == "agent"; assign observed44 := r.life.latestReply.requestId == "R"; assign observed45 := r.life.latestReply.returnedPlan->isEmpty(); assign observed46 := r.life.lastAccepted.record.callerId == "agent"; assign observed47 := r.life.lastAccepted.record.requestId == "R"; assign observed48 := r.life.lastAccepted.record.modelRevision == "old"; assign observed49 := r.life.lastAccepted.record.closed == false; }
then send new ContinuePlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), ruleBlocker = (), saveSucceeded = false, saveBlocker = "store unavailable"), requestId = "R", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed50 := r.life.latestReply.outcome == "saveBlocker"; assign observed51 := r.life.latestReply.recipient == "agent"; assign observed52 := r.life.latestReply.requestId == "R"; assign observed53 := r.life.latestReply.returnedPlan->isEmpty(); assign observed54 := r.life.lastAccepted.record.callerId == "agent"; assign observed55 := r.life.lastAccepted.record.requestId == "R"; assign observed56 := r.life.lastAccepted.record.modelRevision == "old"; assign observed57 := r.life.lastAccepted.record.closed == false; }
then action { assign retainedAtFailure := r.life.lastAccepted.record.plan; }
then send new StartPlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "S", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), modelRevision = "new", scenarioSelections = ("Report")) to s;
then accept after 1 [SI::s];
then action { assign observed58 := s.life.latestReply.outcome == "plan"; assign observed59 := s.life.latestReply.recipient == "engineer"; assign observed60 := s.life.latestReply.requestId == "S"; assign observed61 := s.life.latestReply.returnedPlan->notEmpty(); assign observed62 := s.life.lastAccepted.record.callerId == "engineer"; assign observed63 := s.life.lastAccepted.record.requestId == "S"; assign observed64 := s.life.lastAccepted.record.modelRevision == "new"; assign observed65 := s.life.lastAccepted.record.closed == true; assign observed66 := r.life.lastAccepted.record.plan == retainedAtFailure; }
then send new ContinuePlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed67 := r.life.latestReply.outcome == "refused"; assign observed68 := r.life.latestReply.recipient == "engineer"; assign observed69 := r.life.latestReply.requestId == "R"; assign observed70 := r.life.latestReply.returnedPlan->isEmpty(); assign observed71 := r.life.latestReply.record->isEmpty(); assign observed72 := r.life.lastAccepted.record.callerId == "agent"; assign observed73 := r.life.lastAccepted.record.requestId == "R"; assign observed74 := r.life.lastAccepted.record.modelRevision == "old"; assign observed75 := r.life.lastAccepted.record.closed == false; assign observed76 := r.life.lastAccepted.record.plan == retainedAtFailure; }
then send new ContinuePlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (), resolvedRules = (), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed77 := r.life.latestReply.outcome == "plan"; assign observed78 := r.life.latestReply.recipient == "agent"; assign observed79 := r.life.latestReply.requestId == "R"; assign observed80 := r.life.latestReply.returnedPlan->notEmpty(); assign observed81 := r.life.lastAccepted.record.callerId == "agent"; assign observed82 := r.life.lastAccepted.record.requestId == "R"; assign observed83 := r.life.lastAccepted.record.modelRevision == "old"; assign observed84 := r.life.lastAccepted.record.closed == true; assign observed85 := r.life.latestReply.returnedPlan == retainedAtFailure; assign observed86 := s.life.lastAccepted.record.requestId == "S"; }
then send new ContinuePlanning(callerId = "agent", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed87 := r.life.latestReply.outcome == "refused"; assign observed88 := r.life.latestReply.recipient == "agent"; assign observed89 := r.life.latestReply.requestId == "R"; assign observed90 := r.life.latestReply.returnedPlan->isEmpty(); assign observed91 := r.life.latestReply.record->isEmpty(); assign observed92 := r.life.lastAccepted.record.callerId == "agent"; assign observed93 := r.life.lastAccepted.record.requestId == "R"; assign observed94 := r.life.lastAccepted.record.modelRevision == "old"; assign observed95 := r.life.lastAccepted.record.closed == true; assign observed96 := r.life.lastAccepted.record.plan == retainedAtFailure; }
then done;
}
}