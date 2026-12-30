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
out item candidate : ImplementationPlan[0..1] = ();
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
first start;
then send new StartPlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "R7", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = false, saveBlocker = "store unavailable"), modelRevision = "old", scenarioSelections = ("Report")) to r;
then accept after 1 [SI::s];
then action { assign observed0 := r.life.latestReply.outcome == "saveBlocker"; assign observed1 := r.life.latestReply.recipient == "engineer"; assign observed2 := r.life.latestReply.requestId == "R7"; assign observed3 := r.life.latestReply.returnedPlan->isEmpty(); assign observed4 := r.life.lastAccepted.record.callerId == "engineer"; assign observed5 := r.life.lastAccepted.record.requestId == "R7"; assign observed6 := r.life.lastAccepted.record.modelRevision == "old"; assign observed7 := r.life.lastAccepted.record.closed == false; assign observed8 := SysengUC02Interface::PublicPlanningReply(r.life.latestReply).returnedPlan->isEmpty(); assign observed9 := r.life.lastAccepted.record.plan->notEmpty(); }
then action { assign candidate := r.life.lastAccepted.record.plan; }
then send new ContinuePlanning(callerId = "other", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R7", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed10 := r.life.latestReply.outcome == "refused"; assign observed11 := r.life.latestReply.recipient == "other"; assign observed12 := r.life.latestReply.requestId == "R7"; assign observed13 := r.life.latestReply.returnedPlan->isEmpty(); assign observed14 := r.life.latestReply.record->isEmpty(); assign observed15 := r.life.lastAccepted.record.callerId == "engineer"; assign observed16 := r.life.lastAccepted.record.requestId == "R7"; assign observed17 := r.life.lastAccepted.record.modelRevision == "old"; assign observed18 := r.life.lastAccepted.record.closed == false; assign observed19 := SysengUC02Interface::PublicPlanningReply(r.life.latestReply).returnedPlan->isEmpty(); assign observed20 := r.life.lastAccepted.record.plan == candidate; }
then send new ContinuePlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R7", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed21 := r.life.latestReply.outcome == "plan"; assign observed22 := r.life.latestReply.recipient == "engineer"; assign observed23 := r.life.latestReply.requestId == "R7"; assign observed24 := r.life.latestReply.returnedPlan->notEmpty(); assign observed25 := r.life.lastAccepted.record.callerId == "engineer"; assign observed26 := r.life.lastAccepted.record.requestId == "R7"; assign observed27 := r.life.lastAccepted.record.modelRevision == "old"; assign observed28 := r.life.lastAccepted.record.closed == true; assign observed29 := SysengUC02Interface::PublicPlanningReply(r.life.latestReply).returnedPlan == candidate; }
then send new ContinuePlanning(callerId = "engineer", observations = new PlanningAttempt(allocatedId = "different", record = stale, pending = CallRoute::saveRetry, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ()), requestId = "R7", corrections = ()) to r;
then accept after 1 [SI::s];
then action { assign observed30 := r.life.latestReply.outcome == "refused"; assign observed31 := r.life.latestReply.recipient == "engineer"; assign observed32 := r.life.latestReply.requestId == "R7"; assign observed33 := r.life.latestReply.returnedPlan->isEmpty(); assign observed34 := r.life.latestReply.record->isEmpty(); assign observed35 := r.life.lastAccepted.record.callerId == "engineer"; assign observed36 := r.life.lastAccepted.record.requestId == "R7"; assign observed37 := r.life.lastAccepted.record.modelRevision == "old"; assign observed38 := r.life.lastAccepted.record.closed == true; assign observed39 := SysengUC02Interface::PublicPlanningReply(r.life.latestReply).returnedPlan->isEmpty(); assign observed40 := r.life.lastAccepted.record.plan == candidate; }
then done;
}
}