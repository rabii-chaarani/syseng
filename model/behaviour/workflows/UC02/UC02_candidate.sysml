package SysengUC02Candidate {
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::PlanningAttempt;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;

    private import SysengUC02Selections::PinnedRevision;
    private import SysengUC02Inspect::InspectScope;
    private import SysengUC02Rules::ResolveRulesForRequest;
    private import SysengUC02Ordering::OrderTasks;

    action def BuildCandidate {
        doc /* Plan from the retained revision and selections using current engineer rules.
               An empty result means this call has already replied to its caller. */
        in item callReceipt : PlanningCallResult;
        in item attemptData : PlanningAttempt;
        out item candidate : ImplementationPlan[0..1];
        action readRules : ResolveRulesForRequest {
            in item :>> receipt = callReceipt;
            in item :>> attempt = attemptData;
        }
        action inspect : InspectScope {
            in item :>> revision = PinnedRevision(attemptData, callReceipt.record.modelRevision);
            in item :>> replyRecord = callReceipt;
            in attribute :>> selections = callReceipt.record.scenarioSelections;
            in item :>> resolvedRules = readRules.rules;
        }
        action generateCandidate {
            doc /* Generate one task per closure element. Put prerequisites first,
                   breaking ties by stable model identity. Give each task its
                   observable outcome and each scenario its available action,
                   component, interface and verification references and gap notes.
                   Retain the candidate and its resolved inputs under the ID. */
            assign callReceipt.record.rulesUsed := readRules.rules;
            assign candidate := new ImplementationPlan(
                tasks = OrderTasks(inspect.tasks, ()));
        }
        first start then readRules;
        succession first readRules then ruleRoute;
        decide ruleRoute;
        if readRules.rules->notEmpty() then inspect;
        else noCandidate;
        succession first inspect then scopeRoute;
        decide scopeRoute;
        if inspect.tasks->notEmpty() then generateCandidate;
        else noCandidate;
        merge noCandidate;
        then action withholdPlan { assign candidate := (); }
        then done;
        succession first generateCandidate then done;
    }
}
