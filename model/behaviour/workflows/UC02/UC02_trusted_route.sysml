package SysengUC02TrustedRoute {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Observations::*;
    private import SysengUC02RouteEvidence::VerifiedContinuationRoute;
    private import SysengUC02ScopedLookup::ResolveScopedPlanningRecord;

    action def SelectTrustedPlanningRoute {
        doc /* A fresh submission has no earlier accepted state. A follow-up
               settles both scoped observations inside its admitted sequence
               before it can select a route. No receipt or effect is produced. */
        in item incoming : PlanningCall;
        in attribute caller : String;
        in item evidence : PlanningWorkflowObservations;
        out attribute route : CallRoute[0..1];
        out attribute requestedRevision : String[0..1];
        out attribute retainedPin : String[0..1];
        out item accepted : RequestEvidence[0..1];

        action lookup : ResolveScopedPlanningRecord {
            in item :>> observations = evidence;
        }

        first start then submission;
        decide submission;
        if incoming istype NewPlanningCall then chooseFresh;
        else lookup;
        action chooseFresh {
            assign route := CallRoute::fresh;
            assign requestedRevision := (incoming as NewPlanningCall).modelRevision;
        }
        then done;
        succession first lookup then lookupVerdict;
        decide lookupVerdict;
        if lookup.selected->notEmpty() then chooseContinuation;
        else done;
        action chooseContinuation {
            assign accepted := lookup.selected.record;
            assign route := VerifiedContinuationRoute(lookup.selected, caller, (incoming as PlanningFollowUp).requestId);
            assign requestedRevision := if route->isEmpty() or route == CallRoute::refused ? () else accepted.modelRevision;
            assign retainedPin := if route->isEmpty() or route == CallRoute::refused ? () else lookup.selected.pinnedRevisionKey;
        }
        then done;
    }
}
