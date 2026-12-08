package SysengUC02TrustedAcceptance {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::ImplementationPlan;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02TrustedSettlement::*;
    private import SysengUC02TrustedOutcome::ClassifyObservedPlanningResult;

    calc def JudgeTrustedPlanningSettlement {
        doc /* Choose a state transition only from an attributable result.
               Uncertain effects establish neither retry nor closure. */
        in attribute order : PlanningOrderDisposition;
        in attribute caller : String;
        in attribute requestId : String;
        in item evidence : TrustedPlanningSettlementEvidence[0..1];
        in item retainedPlan : ImplementationPlan[0..1];
        return attribute settlement : PlanningSettlement =
            if order == PlanningOrderDisposition::operationError ? PlanningSettlement::preserveAccepted else
            if evidence->isEmpty() or not evidence.boundToAdmittedInvocation ? PlanningSettlement::effectUnresolved else
            if evidence.observation == PlanningEffectObservation::abortedBeforeEffect ? PlanningSettlement::preserveAccepted else
            if evidence.observation == PlanningEffectObservation::effectUnestablished or evidence.reply->isEmpty() ?
                PlanningSettlement::effectUnresolved else
            if evidence.reply.recipient != caller or evidence.reply.requestId != requestId ?
                PlanningSettlement::effectUnresolved
            else ClassifyObservedPlanningResult(order, evidence, retainedPlan);
    }
}
