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
out attribute selections5 : String[*];
out attribute tasks5 : String[*] ordered;
out attribute observableOutcome5 : String[*] ordered nonunique;
out attribute actions5 : String[*] ordered nonunique;
out attribute components5 : String[*] ordered nonunique;
out attribute interfaces5 : String[*] ordered nonunique;
out attribute verificationCases5 : String[*] ordered nonunique;
out attribute gapNotes5 : String[*] ordered nonunique;
out attribute prerequisites5 : String[*] ordered nonunique;
out attribute reportPrerequisites5 : String[*] ordered;
out attribute reviewPrerequisites5 : String[*] ordered;
out attribute usedRules5 : String[*];
out attribute savedSame5 : Boolean;
out attribute id6 : String;
out attribute recipient6 : String;
out attribute outcome6 : String;
out attribute details6 : String[*] ordered nonunique;
out attribute hasPlan6 : Boolean;
out attribute closed6 : Boolean;
out attribute revision6 : String;
out attribute id7 : String;
out attribute recipient7 : String;
out attribute outcome7 : String;
out attribute details7 : String[*] ordered nonunique;
out attribute hasPlan7 : Boolean;
out attribute closed7 : Boolean;
out attribute revision7 : String;
out attribute selections7 : String[*];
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
out attribute id8 : String;
out attribute recipient8 : String;
out attribute outcome8 : String;
out attribute details8 : String[*] ordered nonunique;
out attribute hasPlan8 : Boolean;
out attribute closed8 : Boolean;
out attribute revision8 : String;
out attribute id9 : String;
out attribute recipient9 : String;
out attribute outcome9 : String;
out attribute details9 : String[*] ordered nonunique;
out attribute hasPlan9 : Boolean;
out attribute closed9 : Boolean;
out attribute revision9 : String;
out attribute selections9 : String[*];
out attribute tasks9 : String[*] ordered;
out attribute observableOutcome9 : String[*] ordered nonunique;
out attribute actions9 : String[*] ordered nonunique;
out attribute components9 : String[*] ordered nonunique;
out attribute interfaces9 : String[*] ordered nonunique;
out attribute verificationCases9 : String[*] ordered nonunique;
out attribute gapNotes9 : String[*] ordered nonunique;
out attribute prerequisites9 : String[*] ordered nonunique;
out attribute reportPrerequisites9 : String[*] ordered;
out attribute reviewPrerequisites9 : String[*] ordered;
out attribute usedRules9 : String[*];
out attribute savedSame9 : Boolean;
out attribute id10 : String;
out attribute recipient10 : String;
out attribute outcome10 : String;
out attribute details10 : String[*] ordered nonunique;
out attribute hasPlan10 : Boolean;
out attribute closed10 : Boolean;
out attribute revision10 : String;
out attribute id11 : String;
out attribute recipient11 : String;
out attribute outcome11 : String;
out attribute details11 : String[*] ordered nonunique;
out attribute hasPlan11 : Boolean;
out attribute closed11 : Boolean;
out attribute revision11 : String;
out attribute selections11 : String[*];
out attribute tasks11 : String[*] ordered;
out attribute observableOutcome11 : String[*] ordered nonunique;
out attribute actions11 : String[*] ordered nonunique;
out attribute components11 : String[*] ordered nonunique;
out attribute interfaces11 : String[*] ordered nonunique;
out attribute verificationCases11 : String[*] ordered nonunique;
out attribute gapNotes11 : String[*] ordered nonunique;
out attribute prerequisites11 : String[*] ordered nonunique;
out attribute reportPrerequisites11 : String[*] ordered;
out attribute reviewPrerequisites11 : String[*] ordered;
out attribute usedRules11 : String[*];
out attribute savedSame11 : Boolean;
first start;
then action call1 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "Review"));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R1", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect1 { assign id1 := call1.result.requestId; assign recipient1 := call1.result.recipient; assign outcome1 := call1.result.outcome; assign details1 := call1.result.details; assign hasPlan1 := call1.result.returnedPlan->notEmpty(); assign closed1 := call1.result.record.closed; assign revision1 := call1.result.record.modelRevision; assign tasks1 := call1.result.returnedPlan.tasks.sourceElement; assign observableOutcome1 := call1.result.returnedPlan.tasks.observableOutcome; assign actions1 := call1.result.returnedPlan.tasks.actions; assign components1 := call1.result.returnedPlan.tasks.components; assign interfaces1 := call1.result.returnedPlan.tasks.interfaces; assign verificationCases1 := call1.result.returnedPlan.tasks.verificationCases; assign gapNotes1 := call1.result.returnedPlan.tasks.gapNotes; assign prerequisites1 := call1.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites1 := call1.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites1 := call1.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules1 := call1.result.record.rulesUsed.content; assign savedSame1 := call1.result.returnedPlan == call1.result.record.plan; }
then action call2 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "Review"));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R2", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect2 { assign id2 := call2.result.requestId; assign recipient2 := call2.result.recipient; assign outcome2 := call2.result.outcome; assign details2 := call2.result.details; assign hasPlan2 := call2.result.returnedPlan->notEmpty(); assign closed2 := call2.result.record.closed; assign revision2 := call2.result.record.modelRevision; assign tasks2 := call2.result.returnedPlan.tasks.sourceElement; assign observableOutcome2 := call2.result.returnedPlan.tasks.observableOutcome; assign actions2 := call2.result.returnedPlan.tasks.actions; assign components2 := call2.result.returnedPlan.tasks.components; assign interfaces2 := call2.result.returnedPlan.tasks.interfaces; assign verificationCases2 := call2.result.returnedPlan.tasks.verificationCases; assign gapNotes2 := call2.result.returnedPlan.tasks.gapNotes; assign prerequisites2 := call2.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites2 := call2.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites2 := call2.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules2 := call2.result.record.rulesUsed.content; assign savedSame2 := call2.result.returnedPlan == call2.result.record.plan; }
then action call3 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "Review"));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R3", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect3 { assign id3 := call3.result.requestId; assign recipient3 := call3.result.recipient; assign outcome3 := call3.result.outcome; assign details3 := call3.result.details; assign hasPlan3 := call3.result.returnedPlan->notEmpty(); assign closed3 := call3.result.record.closed; assign revision3 := call3.result.record.modelRevision; assign tasks3 := call3.result.returnedPlan.tasks.sourceElement; assign observableOutcome3 := call3.result.returnedPlan.tasks.observableOutcome; assign actions3 := call3.result.returnedPlan.tasks.actions; assign components3 := call3.result.returnedPlan.tasks.components; assign interfaces3 := call3.result.returnedPlan.tasks.interfaces; assign verificationCases3 := call3.result.returnedPlan.tasks.verificationCases; assign gapNotes3 := call3.result.returnedPlan.tasks.gapNotes; assign prerequisites3 := call3.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites3 := call3.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites3 := call3.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules3 := call3.result.record.rulesUsed.content; assign savedSame3 := call3.result.returnedPlan == call3.result.record.plan; }
then action call4 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "Review"));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R4", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (), resolvedRules = (), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect4 { assign id4 := call4.result.requestId; assign recipient4 := call4.result.recipient; assign outcome4 := call4.result.outcome; assign details4 := call4.result.details; assign hasPlan4 := call4.result.returnedPlan->notEmpty(); assign closed4 := call4.result.record.closed; assign revision4 := call4.result.record.modelRevision; }
then action call5 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R4", corrections = ());
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R5", record = call4.result.record, pending = call4.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect5 { assign id5 := call5.result.requestId; assign recipient5 := call5.result.recipient; assign outcome5 := call5.result.outcome; assign details5 := call5.result.details; assign hasPlan5 := call5.result.returnedPlan->notEmpty(); assign closed5 := call5.result.record.closed; assign revision5 := call5.result.record.modelRevision; assign selections5 := call5.result.record.scenarioSelections; assign tasks5 := call5.result.returnedPlan.tasks.sourceElement; assign observableOutcome5 := call5.result.returnedPlan.tasks.observableOutcome; assign actions5 := call5.result.returnedPlan.tasks.actions; assign components5 := call5.result.returnedPlan.tasks.components; assign interfaces5 := call5.result.returnedPlan.tasks.interfaces; assign verificationCases5 := call5.result.returnedPlan.tasks.verificationCases; assign gapNotes5 := call5.result.returnedPlan.tasks.gapNotes; assign prerequisites5 := call5.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites5 := call5.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites5 := call5.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules5 := call5.result.record.rulesUsed.content; assign savedSame5 := call5.result.returnedPlan == call5.result.record.plan; }
then action call6 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "X"));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R6", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect6 { assign id6 := call6.result.requestId; assign recipient6 := call6.result.recipient; assign outcome6 := call6.result.outcome; assign details6 := call6.result.details; assign hasPlan6 := call6.result.returnedPlan->notEmpty(); assign closed6 := call6.result.record.closed; assign revision6 := call6.result.record.modelRevision; }
then action call7 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R6", corrections = (new ScenarioSelectionCorrection(unresolvedSelection = "X", replacementSelection = "Review")));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R7", record = call6.result.record, pending = call6.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect7 { assign id7 := call7.result.requestId; assign recipient7 := call7.result.recipient; assign outcome7 := call7.result.outcome; assign details7 := call7.result.details; assign hasPlan7 := call7.result.returnedPlan->notEmpty(); assign closed7 := call7.result.record.closed; assign revision7 := call7.result.record.modelRevision; assign selections7 := call7.result.record.scenarioSelections; assign tasks7 := call7.result.returnedPlan.tasks.sourceElement; assign observableOutcome7 := call7.result.returnedPlan.tasks.observableOutcome; assign actions7 := call7.result.returnedPlan.tasks.actions; assign components7 := call7.result.returnedPlan.tasks.components; assign interfaces7 := call7.result.returnedPlan.tasks.interfaces; assign verificationCases7 := call7.result.returnedPlan.tasks.verificationCases; assign gapNotes7 := call7.result.returnedPlan.tasks.gapNotes; assign prerequisites7 := call7.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites7 := call7.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites7 := call7.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules7 := call7.result.record.rulesUsed.content; assign savedSame7 := call7.result.returnedPlan == call7.result.record.plan; }
then action call8 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "Review"));
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R8", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ConfiguredPlanningRule(content = "cannot resolve")), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = "unknown rule target", saveSucceeded = true, saveBlocker = ());
        }
then action inspect8 { assign id8 := call8.result.requestId; assign recipient8 := call8.result.recipient; assign outcome8 := call8.result.outcome; assign details8 := call8.result.details; assign hasPlan8 := call8.result.returnedPlan->notEmpty(); assign closed8 := call8.result.record.closed; assign revision8 := call8.result.record.modelRevision; }
then action call9 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R8", corrections = ());
            in attribute :>> callerId = "agent";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R9", record = call8.result.record, pending = call8.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect9 { assign id9 := call9.result.requestId; assign recipient9 := call9.result.recipient; assign outcome9 := call9.result.outcome; assign details9 := call9.result.details; assign hasPlan9 := call9.result.returnedPlan->notEmpty(); assign closed9 := call9.result.record.closed; assign revision9 := call9.result.record.modelRevision; assign selections9 := call9.result.record.scenarioSelections; assign tasks9 := call9.result.returnedPlan.tasks.sourceElement; assign observableOutcome9 := call9.result.returnedPlan.tasks.observableOutcome; assign actions9 := call9.result.returnedPlan.tasks.actions; assign components9 := call9.result.returnedPlan.tasks.components; assign interfaces9 := call9.result.returnedPlan.tasks.interfaces; assign verificationCases9 := call9.result.returnedPlan.tasks.verificationCases; assign gapNotes9 := call9.result.returnedPlan.tasks.gapNotes; assign prerequisites9 := call9.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites9 := call9.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites9 := call9.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules9 := call9.result.record.rulesUsed.content; assign savedSame9 := call9.result.returnedPlan == call9.result.record.plan; }
then action call10 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new NewPlanningCall(modelRevision = "old", scenarioSelections = ("Report", "Review"));
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R10", record = (), pending = CallRoute::fresh, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ConfiguredPlanningRule(content = "cannot resolve")), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))), ruleBlocker = "unknown rule target", saveSucceeded = true, saveBlocker = ());
        }
then action inspect10 { assign id10 := call10.result.requestId; assign recipient10 := call10.result.recipient; assign outcome10 := call10.result.outcome; assign details10 := call10.result.details; assign hasPlan10 := call10.result.returnedPlan->notEmpty(); assign closed10 := call10.result.record.closed; assign revision10 := call10.result.record.modelRevision; }
then action call11 : GenerateImplementationPlanWorkflow {
            in item :>> planningInput = new PlanningFollowUp(requestId = "R10", corrections = ());
            in attribute :>> callerId = "engineer";
            in item :>> observationSet = new PlanningAttempt(allocatedId = "R11", record = call10.result.record, pending = call10.result.pending, revisions = (newer, earlier), configuredRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), resolvedRules = (new ResolvedPlanningRule(content = "shared interface", prerequisiteLinks = (new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"), new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))), new ResolvedPlanningRule(content = "include option", prerequisiteLinks = (new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))), ruleBlocker = (), saveSucceeded = true, saveBlocker = ());
        }
then action inspect11 { assign id11 := call11.result.requestId; assign recipient11 := call11.result.recipient; assign outcome11 := call11.result.outcome; assign details11 := call11.result.details; assign hasPlan11 := call11.result.returnedPlan->notEmpty(); assign closed11 := call11.result.record.closed; assign revision11 := call11.result.record.modelRevision; assign selections11 := call11.result.record.scenarioSelections; assign tasks11 := call11.result.returnedPlan.tasks.sourceElement; assign observableOutcome11 := call11.result.returnedPlan.tasks.observableOutcome; assign actions11 := call11.result.returnedPlan.tasks.actions; assign components11 := call11.result.returnedPlan.tasks.components; assign interfaces11 := call11.result.returnedPlan.tasks.interfaces; assign verificationCases11 := call11.result.returnedPlan.tasks.verificationCases; assign gapNotes11 := call11.result.returnedPlan.tasks.gapNotes; assign prerequisites11 := call11.result.returnedPlan.tasks.prerequisites; assign reportPrerequisites11 := call11.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Report" }.prerequisites; assign reviewPrerequisites11 := call11.result.returnedPlan.tasks->select { in task : ImplementationTask; task.sourceElement == "Review" }.prerequisites; assign usedRules11 := call11.result.record.rulesUsed.content; assign savedSame11 := call11.result.returnedPlan == call11.result.record.plan; }
then done;
}
}