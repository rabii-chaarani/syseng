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
out attribute selections3 : String[*];
out attribute id4 : String;
out attribute recipient4 : String;
out attribute outcome4 : String;
out attribute details4 : String[*] ordered nonunique;
out attribute hasPlan4 : Boolean;
out attribute closed4 : Boolean;
out attribute revision4 : String;
out attribute id5 : String;
out attribute recipient5 : String;
out attribute outcome5 : String;
out attribute details5 : String[*] ordered nonunique;
out attribute hasPlan5 : Boolean;
out attribute closed5 : Boolean;
out attribute revision5 : String;
out attribute id6 : String;
out attribute recipient6 : String;
out attribute outcome6 : String;
out attribute details6 : String[*] ordered nonunique;
out attribute hasPlan6 : Boolean;
out attribute closed6 : Boolean;
out attribute revision6 : String;
out attribute tasks6 : String[*] ordered;
out attribute observableOutcome6 : String[*] ordered nonunique;
out attribute actions6 : String[*] ordered nonunique;
out attribute components6 : String[*] ordered nonunique;
out attribute interfaces6 : String[*] ordered nonunique;
out attribute verificationCases6 : String[*] ordered nonunique;
out attribute gapNotes6 : String[*] ordered nonunique;
out attribute prerequisites6 : String[*] ordered nonunique;
out attribute reportPrerequisites6 : String[*] ordered;
out attribute reviewPrerequisites6 : String[*] ordered;
out attribute usedRules6 : String[*];
out attribute id7 : String;
out attribute recipient7 : String;
out attribute outcome7 : String;
out attribute details7 : String[*] ordered nonunique;
out attribute hasPlan7 : Boolean;
out attribute closed7 : Boolean;
out attribute revision7 : String;
out attribute sameCandidate7 : Boolean;
out attribute tasks7 : String[*] ordered;
out attribute observableOutcome7 : String[*] ordered nonunique;
out attribute actions7 : String[*] ordered nonunique;
out attribute components7 : String[*] ordered nonunique;
out attribute interfaces7 : String[*] ordered nonunique;
out attribute verificationCases7 : String[*] ordered nonunique;
out attribute gapNotes7 : String[*] ordered nonunique;
out attribute prerequisites7 : String[*] ordered nonunique;
out attribute reportPrerequisites7 : String[*] ordered;
out attribute reviewPrerequisites7 : String[*] ordered;
out attribute usedRules7 : String[*];
out attribute savedSame7 : Boolean;
first start;
then action call1 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "X", "Y"));
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R1", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect1 { assign id1 := call1.result.requestId; assign recipient1 := call1.result.recipient; assign outcome1 := call1.result.outcome; assign details1 := call1.result.details; assign hasPlan1 := call1.result.returnedPlan->notEmpty(); assign closed1 := call1.result.record.closed; assign revision1 := call1.result.record.modelRevision; }
then action call2 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R1", corrections = ());
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R2", record = call1.result.record, pending = call1.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect2 { assign id2 := call2.result.requestId; assign recipient2 := call2.result.recipient; assign outcome2 := call2.result.outcome; assign details2 := call2.result.details; assign hasPlan2 := call2.result.returnedPlan->notEmpty(); }
then action call3 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R1", corrections = (new ScenarioSelectionCorrection(unresolvedSelection = "X", replacementSelection = "Review")));
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R3", record = call1.result.record, pending = call1.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect3 { assign id3 := call3.result.requestId; assign recipient3 := call3.result.recipient; assign outcome3 := call3.result.outcome; assign details3 := call3.result.details; assign hasPlan3 := call3.result.returnedPlan->notEmpty(); assign closed3 := call3.result.record.closed; assign revision3 := call3.result.record.modelRevision; assign selections3 := call3.result.record.scenarioSelections; }
then action call4 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R1", corrections = (new ScenarioSelectionCorrection(unresolvedSelection = "Y", replacementSelection = "Report")));
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R4", record = call3.result.record, pending = call3.result.pending, revisions = (newer, earlier), configuredRules = (), resolvedRules = (), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect4 { assign id4 := call4.result.requestId; assign recipient4 := call4.result.recipient; assign outcome4 := call4.result.outcome; assign details4 := call4.result.details; assign hasPlan4 := call4.result.returnedPlan->notEmpty(); assign closed4 := call4.result.record.closed; assign revision4 := call4.result.record.modelRevision; }
then action call5 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R1", corrections = ());
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R5", record = call4.result.record, pending = call4.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ConfiguredPlanningRule(content = "cannot resolve")), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = "unknown rule target", saveSucceeded = true, saveBlocker = ());
        }
then action inspect5 { assign id5 := call5.result.requestId; assign recipient5 := call5.result.recipient; assign outcome5 := call5.result.outcome; assign details5 := call5.result.details; assign hasPlan5 := call5.result.returnedPlan->notEmpty(); assign closed5 := call5.result.record.closed; assign revision5 := call5.result.record.modelRevision; }
then action call6 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R1", corrections = ());
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R6", record = call5.result.record, pending = call5.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), ruleBlocker = (), saveSucceeded = false, saveBlocker = "disk full");
        }
then action inspect6 { assign id6 := call6.result.requestId; assign recipient6 := call6.result.recipient; assign outcome6 := call6.result.outcome; assign details6 := call6.result.details; assign hasPlan6 := call6.result.returnedPlan->notEmpty(); assign closed6 := call6.result.record.closed; assign revision6 := call6.result.record.modelRevision; assign tasks6 := call6.result.record.plan.tasks.sourceElement; assign observableOutcome6 := call6.result.record.plan.tasks.observableOutcome; assign actions6 := call6.result.record.plan.tasks.actions; assign components6 := call6.result.record.plan.tasks.components; assign interfaces6 := call6.result.record.plan.tasks.interfaces; assign verificationCases6 := call6.result.record.plan.tasks.verificationCases; assign gapNotes6 := call6.result.record.plan.tasks.gapNotes; assign prerequisites6 := call6.result.record.plan.tasks.prerequisites; assign reportPrerequisites6 := call6.result.record.plan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites6 := call6.result.record.plan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules6 := call6.result.record.rulesUsed.content; }
then action call7 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R1", corrections = ());
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R7", record = call6.result.record, pending = call6.result.pending, revisions = (newer, earlier), configuredRules = (), resolvedRules = (), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect7 { assign id7 := call7.result.requestId; assign recipient7 := call7.result.recipient; assign outcome7 := call7.result.outcome; assign details7 := call7.result.details; assign hasPlan7 := call7.result.returnedPlan->notEmpty(); assign closed7 := call7.result.record.closed; assign revision7 := call7.result.record.modelRevision; assign sameCandidate7 := call7.result.returnedPlan == call6.result.record.plan; assign tasks7 := call7.result.returnedPlan.tasks.sourceElement; assign observableOutcome7 := call7.result.returnedPlan.tasks.observableOutcome; assign actions7 := call7.result.returnedPlan.tasks.actions; assign components7 := call7.result.returnedPlan.tasks.components; assign interfaces7 := call7.result.returnedPlan.tasks.interfaces; assign verificationCases7 := call7.result.returnedPlan.tasks.verificationCases; assign gapNotes7 := call7.result.returnedPlan.tasks.gapNotes; assign prerequisites7 := call7.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites7 := call7.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites7 := call7.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules7 := call7.result.record.rulesUsed.content; assign savedSame7 := call7.result.returnedPlan == call7.result.record.plan; }
then done;
}
}