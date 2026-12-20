package SysengUC02Selections {
    private import SysengUC02Scope::UniqueKeys;
    private import ScalarValues::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::*;
    private import ControlFunctions::*;
    private import SysengPlanningTypes::*;
    private import SequenceFunctions::*;

    calc def PinnedRevision {
        doc /* Resolve the exact revision of the active request. */
        in ref attempt : PlanningAttempt;
        in attribute key : String;
        return ref revision : PlanningRevision[0..1] = attempt.revisions->select {
            in rev : PlanningRevision; rev.revisionKey == key
        };
    }

    calc def SelectedScenarios {
        doc /* A correction replaces only its unresolved original. A retry retains
               the selections of the pinned request. */
        in ref incoming : PlanningCall;
        in ref previous : PlanningRecord[0..1];
        in attribute route : CallRoute;
        ref corrections : ScenarioSelectionCorrection[*] = if route == CallRoute::correction ?
            (incoming as PlanningFollowUp).corrections->select { in c : ScenarioSelectionCorrection;
                previous.unresolvedSelections->includes(c.unresolvedSelection) } else ();
        return attribute selections : String[*] = if route == CallRoute::fresh ?
            (incoming as NewPlanningCall).scenarioSelections else
            if route != CallRoute::correction ? previous.scenarioSelections else
            UniqueKeys((previous.scenarioSelections->select { in key : String;
                not corrections->exists { in c : ScenarioSelectionCorrection; c.unresolvedSelection == key } }, corrections->collect { in c : ScenarioSelectionCorrection; c.replacementSelection }));
    }

    action def PrepareSelections {
        doc /* Open a fresh request or continue the original caller's corrections. */
        in item receipt : PlanningCallResult;
        in item attempt : PlanningAttempt;
        out attribute ready : Boolean = false;
        action resolveRevision { out attribute available : Boolean = PinnedRevision(attempt, receipt.record.modelRevision)->notEmpty(); }
        action replyUnavailableRevision {
            doc /* Identify the unavailable revision and withhold the plan. */
            assign receipt.outcome := "unavailableRevision";
            assign receipt.details := receipt.record.modelRevision;
        }
        action resolveSelections {
            doc /* Resolve every remaining selection at the pinned revision. */
            out attribute unresolved : String[*] = receipt.record.scenarioSelections->select {
                in key : String; not PinnedRevision(attempt, receipt.record.modelRevision).scenarioNames->includes(key)
            };
        }
        action replyUnresolvedSelections {
            doc /* Return the ID and every unresolved selection, retaining valid
                   selections and keeping the request open. */
            assign receipt.outcome := "unresolvedSelections";
            assign receipt.details := resolveSelections.unresolved;
            assign receipt.record.unresolvedSelections := resolveSelections.unresolved;
            assign receipt.pending := CallRoute::correction;
        }
        action closeRequest {
            doc /* Close the ID after the failure reply. */
            assign receipt.record.closed := true;
        }
        first start then selectEntry;
        decide selectEntry;
        if receipt.pending == CallRoute::fresh then resolveRevision;
        else selectionsReady;
        succession first resolveRevision then revisionRoute;
        decide revisionRoute;
        if resolveRevision.available then selectionsReady;
        else replyUnavailableRevision;
        succession first replyUnavailableRevision then closeRequest;
        merge selectionsReady;
        then resolveSelections;
        succession first resolveSelections then selectionRoute;
        decide selectionRoute;
        if resolveSelections.unresolved->notEmpty() then replyUnresolvedSelections;
        else continuePlanning;
        action continuePlanning { assign ready := true; } then done;
        succession first closeRequest then done;
        succession first replyUnresolvedSelections then done;
    }
}
