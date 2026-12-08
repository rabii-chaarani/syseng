package SysengUC02TrustedInspection {
    private import ScalarValues::String;
    private import SequenceFunctions::notEmpty;
    private import SysengPlanningTypes::ImplementationPlan;
    private import SysengUC02Attempt::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Inspect::InspectScope;
    private import SysengUC02TrustedSelection::TrustedPlanningWorkSelection;

    action def InspectTrustedPlanningWork {
        doc /* Inspect the pinned revision with precisely the selections and
               rules established by the admitted order. Keep the result
               provisional until the operation settles. */
        in item selected : TrustedPlanningWorkSelection;
        in attribute caller : String;
        in attribute requestId : String;
        out item inspected : PlanningCallResult;
        out item candidate : ImplementationPlan[0..1];

        first start;
        then action prepare {
            assign inspected := new PlanningCallResult(recipient = caller, requestId = requestId,
                outcome = "pending", details = (), returnedPlan = (), pending = selected.route,
                record = new RequestEvidence(requestId = requestId, callerId = caller,
                    modelRevision = selected.requestedRevision, scenarioSelections = selected.selections,
                    unresolvedSelections = selected.unresolved, rulesUsed = selected.rules, plan = (), closed = false));
        }
        then action inspect : InspectScope {
            in item :>> revision = selected.revision;
            in item :>> replyRecord = inspected;
            in attribute :>> selections = selected.selections;
            in item :>> resolvedRules = selected.rules;
        }
        then action build {
            assign candidate := if inspect.tasks->notEmpty() ? new ImplementationPlan(tasks = inspect.tasks) else ();
        }
        then done;
    }
}
