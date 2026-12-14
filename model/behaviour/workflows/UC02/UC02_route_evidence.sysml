package SysengUC02RouteEvidence {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC02Attempt::CallRoute;
    private import SysengUC02Observations::ScopedPlanningObservation;

    calc def VerifiedContinuationRoute {
        doc /* Use a settled scoped miss for refusal. Treat inconsistent
               identity or an inapplicable open route as an operation error. */
        in item scoped : ScopedPlanningObservation;
        in attribute caller : String;
        in attribute requestId : String;
        return attribute route : CallRoute[0..1] =
            if scoped.record->isEmpty() ? CallRoute::refused else
            if scoped.record.callerId != caller or scoped.record.requestId != requestId ? () else
            if scoped.record.closed ? CallRoute::refused else
            if scoped.pending == CallRoute::saveRetry ? CallRoute::saveRetry else
            if scoped.pinnedRevisionKey->isEmpty() or scoped.pinnedRevisionKey == "" ? () else
            if scoped.pending == CallRoute::correction or scoped.pending == CallRoute::ruleRetry ?
                scoped.pending else ();
    }
}
