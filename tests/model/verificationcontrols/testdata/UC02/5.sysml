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
out attribute id2 : String;
out attribute recipient2 : String;
out attribute outcome2 : String;
out attribute details2 : String[*] ordered nonunique;
out attribute hasPlan2 : Boolean;
out attribute id3 : String;
out attribute recipient3 : String;
out attribute outcome3 : String;
out attribute details3 : String[*] ordered nonunique;
out attribute hasPlan3 : Boolean;
out attribute closed3 : Boolean;
out attribute revision3 : String;
out attribute tasks3 : String[*] ordered;
out attribute observableOutcome3 : String[*] ordered nonunique;
out attribute actions3 : String[*] ordered nonunique;
out attribute components3 : String[*] ordered nonunique;
out attribute interfaces3 : String[*] ordered nonunique;
out attribute verificationCases3 : String[*] ordered nonunique;
out attribute gapNotes3 : String[*] ordered nonunique;
out attribute prerequisites3 : String[*] ordered nonunique;
out attribute reportPrerequisites3 : String[*] ordered;
out attribute reviewPrerequisites3 : String[*] ordered;
out attribute usedRules3 : String[*];
out attribute savedSame3 : Boolean;
first start;
then action call1 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "DeclaredA"));
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R1", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect1 { assign id1 := call1.result.requestId; assign recipient1 := call1.result.recipient; assign outcome1 := call1.result.outcome; assign details1 := call1.result.details; assign hasPlan1 := call1.result.returnedPlan->notEmpty(); assign closed1 := call1.result.record.closed; assign revision1 := call1.result.record.modelRevision; }
then action call2 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R1", corrections = ());
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R2", record = call1.result.record, pending = call1.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect2 { assign id2 := call2.result.requestId; assign recipient2 := call2.result.recipient; assign outcome2 := call2.result.outcome; assign details2 := call2.result.details; assign hasPlan2 := call2.result.returnedPlan->notEmpty(); }
then action call3 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "new", scenarioSelections = ("Report", "DeclaredA"));
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R3", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect3 { assign id3 := call3.result.requestId; assign recipient3 := call3.result.recipient; assign outcome3 := call3.result.outcome; assign details3 := call3.result.details; assign hasPlan3 := call3.result.returnedPlan->notEmpty(); assign closed3 := call3.result.record.closed; assign revision3 := call3.result.record.modelRevision; assign tasks3 := call3.result.returnedPlan.tasks.sourceElement; assign observableOutcome3 := call3.result.returnedPlan.tasks.observableOutcome; assign actions3 := call3.result.returnedPlan.tasks.actions; assign components3 := call3.result.returnedPlan.tasks.components; assign interfaces3 := call3.result.returnedPlan.tasks.interfaces; assign verificationCases3 := call3.result.returnedPlan.tasks.verificationCases; assign gapNotes3 := call3.result.returnedPlan.tasks.gapNotes; assign prerequisites3 := call3.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites3 := call3.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites3 := call3.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules3 := call3.result.record.rulesUsed.content; assign savedSame3 := call3.result.returnedPlan == call3.result.record.plan; }
then done;
}
}