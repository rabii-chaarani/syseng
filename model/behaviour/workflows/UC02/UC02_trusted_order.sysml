package SysengUC02TrustedOrder {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Observations::*;
    private import SysengUC02EvidenceOrder::*;
    private import SysengUC02TrustedRoute::SelectTrustedPlanningRoute;
    private import SysengUC02PlanInputOrder::CheckTrustedPlanInputs;

    action def OrderTrustedPlanningCall {
        doc /* Establish the next domain action in order from the admitted
               request and trusted observations. Stage 5.2 binds the resulting
               order to the owning lifecycle. This action mutates no record. */
        in item incoming : PlanningCall;
        in attribute caller : String;
        in item observations : PlanningWorkflowObservations;
        out attribute disposition : PlanningOrderDisposition = PlanningOrderDisposition::operationError;

        action selectRoute : SelectTrustedPlanningRoute {
            in item :>> incoming = OrderTrustedPlanningCall::incoming;
            in attribute :>> caller = OrderTrustedPlanningCall::caller;
            in item :>> evidence = observations;
        }
        action verifyRevision : AcquirePlanningRevisionEvidence {
            in attribute :>> requestedKey = selectRoute.requestedRevision;
            in attribute :>> retainedPin = selectRoute.retainedPin;
            in item :>> observation = observations.revision;
        }
        action checkPlanInputs : CheckTrustedPlanInputs {
            in item :>> incoming = OrderTrustedPlanningCall::incoming;
            in item :>> accepted = selectRoute.accepted;
            in attribute :>> route = selectRoute.route;
            in item :>> revision = verifyRevision.revision;
            in attribute :>> pin = verifyRevision.pin;
            in item :>> evidence = observations;
        }
        first start then selectRoute;
        succession first selectRoute then admittedRoute;
        decide admittedRoute;
        if selectRoute.route->isEmpty() then done;
        if selectRoute.route == CallRoute::refused then refuse;
        if selectRoute.route == CallRoute::saveRetry then useRetainedCandidate;
        if selectRoute.route != CallRoute::fresh and selectRoute.retainedPin->isEmpty() then done;
        else verifyRevision;
        action refuse { assign disposition := PlanningOrderDisposition::refuse; }
        then done;
        action useRetainedCandidate {
            assign disposition := if selectRoute.accepted.plan->notEmpty() ?
                PlanningOrderDisposition::saveRetainedCandidate else PlanningOrderDisposition::operationError;
        }
        then done;
        succession first verifyRevision then revisionRoute;
        decide revisionRoute;
        if verifyRevision.revisionDisposition == RevisionDisposition::aborted then done;
        if verifyRevision.revisionDisposition == RevisionDisposition::unavailable then closeUnavailable;
        else checkPlanInputs;
        action closeUnavailable { assign disposition := PlanningOrderDisposition::closeUnavailableRevision; }
        then done;
        succession first checkPlanInputs then reportNextAction;
        action reportNextAction { assign disposition := checkPlanInputs.readinessVerdict; }
        then done;
    }
}
