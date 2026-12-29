package Fixture {
private import ScalarValues::*;
private import SequenceFunctions::*;
private import SysengPlanningTypes::*;
private import SysengUC02Attempt::*;
private import SysengUC02Dispatch::*;
[[revisions]]
item stale : RequestEvidence = new RequestEvidence(requestId="wrong", callerId="alien", modelRevision="new", scenarioSelections="Review", unresolvedSelections=(), closed=true, plan=(), rulesUsed=());
part r { exhibit state life : SysengUC02Lifecycle::UC02RequestLifecycle; }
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
first start;
then send new StartPlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "R", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = false, saveBlocker = "store unavailable"), modelRevision = "old", scenarioSelections = ("Report")) to r;
then accept after 1 [SI::s];
then action { assign observed0 := r.life.latestReply.outcome == "saveBlocker"; assign observed1 := r.life.latestReply.recipient == "engineer"; assign observed2 := r.life.latestReply.requestId == "R"; assign observed3 := r.life.latestReply.returnedPlan->isEmpty(); assign observed4 := r.life.lastAccepted.record.callerId == "engineer"; assign observed5 := r.life.lastAccepted.record.requestId == "R"; assign observed6 := r.life.lastAccepted.record.modelRevision == "old"; assign observed7 := r.life.lastAccepted.record.closed == false; }
then send new ContinuePlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (), resolvedRules = (), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = (new ScenarioSelectionCorrection(unresolvedSelection = "B", replacementSelection = "B"))) to r;
then send new ContinuePlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (), resolvedRules = (), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R", corrections = (new ScenarioSelectionCorrection(unresolvedSelection = "A", replacementSelection = "A"))) to r;
then accept after 1 [SI::s];
then action { assign observed8 := r.life.latestReply.outcome == "refused"; assign observed9 := r.life.latestReply.recipient == "engineer"; assign observed10 := r.life.latestReply.requestId == "R"; assign observed11 := r.life.latestReply.returnedPlan->isEmpty(); assign observed12 := r.life.latestReply.record->isEmpty(); assign observed13 := r.life.lastAccepted.record.callerId == "engineer"; assign observed14 := r.life.lastAccepted.record.requestId == "R"; assign observed15 := r.life.lastAccepted.record.modelRevision == "old"; assign observed16 := r.life.lastAccepted.record.closed == true; assign observed17 := r.life.lastAccepted.outcome == "plan"; assign observed18 := r.life.lastAccepted.returnedPlan == r.life.lastAccepted.record.plan; assign observed19 := (r.life.currentCall as ContinuePlanning).corrections.unresolvedSelection == "A"; }
then done;
}
}