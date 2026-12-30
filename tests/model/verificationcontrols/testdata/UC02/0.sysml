package UC02Fixture {
            private import ScalarValues::*;
            private import ControlFunctions::*;
            private import SequenceFunctions::*;
            private import SysengPlanningTypes::*;
            private import SysengUC02Workflow::*;
            private import SysengUC02Attempt::*;
        [[revisions]]
action exercise {
out attribute id1 : String;
out attribute recipient1 : String;
out attribute outcome1 : String;
out attribute details1 : String[*] ordered nonunique;
out attribute hasPlan1 : Boolean;
out attribute closed1 : Boolean;
out attribute revision1 : String;
out attribute tasks1 : String[*] ordered;
out attribute observableOutcome1 : String[*] ordered nonunique;
out attribute actions1 : String[*] ordered nonunique;
out attribute components1 : String[*] ordered nonunique;
out attribute interfaces1 : String[*] ordered nonunique;
out attribute verificationCases1 : String[*] ordered nonunique;
out attribute gapNotes1 : String[*] ordered nonunique;
out attribute prerequisites1 : String[*] ordered nonunique;
out attribute reportPrerequisites1 : String[*] ordered;
out attribute reviewPrerequisites1 : String[*] ordered;
out attribute usedRules1 : String[*];
out attribute savedSame1 : Boolean;
out attribute id2 : String;
out attribute recipient2 : String;
out attribute outcome2 : String;
out attribute details2 : String[*] ordered nonunique;
out attribute hasPlan2 : Boolean;
out attribute closed2 : Boolean;
out attribute revision2 : String;
out attribute tasks2 : String[*] ordered;
out attribute observableOutcome2 : String[*] ordered nonunique;
out attribute actions2 : String[*] ordered nonunique;
out attribute components2 : String[*] ordered nonunique;
out attribute interfaces2 : String[*] ordered nonunique;
out attribute verificationCases2 : String[*] ordered nonunique;
out attribute gapNotes2 : String[*] ordered nonunique;
out attribute prerequisites2 : String[*] ordered nonunique;
out attribute reportPrerequisites2 : String[*] ordered;
out attribute reviewPrerequisites2 : String[*] ordered;
out attribute usedRules2 : String[*];
out attribute savedSame2 : Boolean;
out attribute id3 : String;
out attribute recipient3 : String;
out attribute outcome3 : String;
out attribute details3 : String[*] ordered nonunique;
out attribute hasPlan3 : Boolean;
first start;
then action call1 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Review", "Report"));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R1", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect1 { assign id1 := call1.result.requestId; assign recipient1 := call1.result.recipient; assign outcome1 := call1.result.outcome; assign details1 := call1.result.details; assign hasPlan1 := call1.result.returnedPlan->notEmpty(); assign closed1 := call1.result.record.closed; assign revision1 := call1.result.record.modelRevision; assign tasks1 := call1.result.returnedPlan.tasks.sourceElement; assign observableOutcome1 := call1.result.returnedPlan.tasks.observableOutcome; assign actions1 := call1.result.returnedPlan.tasks.actions; assign components1 := call1.result.returnedPlan.tasks.components; assign interfaces1 := call1.result.returnedPlan.tasks.interfaces; assign verificationCases1 := call1.result.returnedPlan.tasks.verificationCases; assign gapNotes1 := call1.result.returnedPlan.tasks.gapNotes; assign prerequisites1 := call1.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites1 := call1.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites1 := call1.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules1 := call1.result.record.rulesUsed.content; assign savedSame1 := call1.result.returnedPlan == call1.result.record.plan; }
then action call2 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "Review"));
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R2", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect2 { assign id2 := call2.result.requestId; assign recipient2 := call2.result.recipient; assign outcome2 := call2.result.outcome; assign details2 := call2.result.details; assign hasPlan2 := call2.result.returnedPlan->notEmpty(); assign closed2 := call2.result.record.closed; assign revision2 := call2.result.record.modelRevision; assign tasks2 := call2.result.returnedPlan.tasks.sourceElement; assign observableOutcome2 := call2.result.returnedPlan.tasks.observableOutcome; assign actions2 := call2.result.returnedPlan.tasks.actions; assign components2 := call2.result.returnedPlan.tasks.components; assign interfaces2 := call2.result.returnedPlan.tasks.interfaces; assign verificationCases2 := call2.result.returnedPlan.tasks.verificationCases; assign gapNotes2 := call2.result.returnedPlan.tasks.gapNotes; assign prerequisites2 := call2.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites2 := call2.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites2 := call2.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules2 := call2.result.record.rulesUsed.content; assign savedSame2 := call2.result.returnedPlan == call2.result.record.plan; }
then action call3 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R2", corrections = ());
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R3", record = call2.result.record, pending = call2.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect3 { assign id3 := call3.result.requestId; assign recipient3 := call3.result.recipient; assign outcome3 := call3.result.outcome; assign details3 := call3.result.details; assign hasPlan3 := call3.result.returnedPlan->notEmpty(); }
then done;
}
}