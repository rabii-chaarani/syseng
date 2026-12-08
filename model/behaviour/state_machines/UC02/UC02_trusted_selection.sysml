package SysengUC02TrustedSelection {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::*;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02TrustedPlanEquality::SamePlanningPlan;
    private import SysengUC02TrustedRuleEquality::SamePlanningRules;

    item def TrustedPlanningSaveIntent {
        doc /* Correlate one governed save request with the owning invocation,
               accepted inputs and exact plan. Provider binding follows in Stage 7. */
        attribute invocationId : String;
        item record : RequestEvidence;
        item candidate : ImplementationPlan;
    }

    item def TrustedPlanningWorkSelection {
        doc /* The verified outputs of the admitted work order, held while the
               lifecycle runs or settles the selected operation. */
        attribute route : CallRoute;
        item accepted : RequestEvidence[0..1];
        attribute requestedRevision : String[0..1];
        attribute pin : String[0..1];
        item revision : PlanningRevision[0..1];
        attribute selections : String[*] ordered;
        attribute unresolved : String[*] ordered;
        item rules : ResolvedPlanningRule[*];
        attribute blocker : String[0..1];
        item proposed : PlanningCallResult[0..1];
        item candidateForEffect : ImplementationPlan[0..1];
        item saveIntent : TrustedPlanningSaveIntent[0..1];
    }
    calc def MatchesAcceptedPlanningInputs {
        doc /* Keep the request identity, revision and resolved planning
               inputs unchanged when restoring or saving an accepted record. */
        in item candidate : RequestEvidence;
        in item accepted : RequestEvidence;
        return attribute matches : Boolean =
            candidate.requestId == accepted.requestId and
            candidate.callerId == accepted.callerId and
            candidate.modelRevision == accepted.modelRevision and
            candidate.scenarioSelections == accepted.scenarioSelections and
            candidate.unresolvedSelections == accepted.unresolvedSelections and
            SamePlanningRules(candidate.rulesUsed, accepted.rulesUsed);
    }

    calc def MatchesAcceptedPlanningCandidate {
        doc /* Preserve the exact original candidate, including known absence. */
        in item candidate : RequestEvidence;
        in item accepted : RequestEvidence;
        return attribute matches : Boolean =
            MatchesAcceptedPlanningInputs(candidate, accepted) and
            (if candidate.plan->isEmpty() ? accepted.plan->isEmpty()
             else accepted.plan->notEmpty() and SamePlanningPlan(candidate.plan, accepted.plan));
    }

    calc def MatchesInspectedPlanningResult {
        doc /* A receipt cannot substitute the admitted revision, selections,
               rules, or candidate produced by conditional inspection. */
        in item result : PlanningCallResult;
        in item work : TrustedPlanningWorkSelection;
        return attribute matches : Boolean =
            MatchesAcceptedPlanningInputs(result.record, work.proposed.record) and
            (if work.candidateForEffect->isEmpty() ?
                result.outcome == "blockingModelGap" and result.details == work.proposed.details and
                result.record.plan->isEmpty()
            else work.saveIntent->notEmpty() and result.record.plan->notEmpty() and SamePlanningPlan(result.record.plan, work.saveIntent.candidate));
    }

    calc def MatchesSelectedPlanningResult {
        doc /* The completed reply must describe the work that actually ran. */
        in attribute order : PlanningOrderDisposition;
        in item result : PlanningCallResult;
        in item work : TrustedPlanningWorkSelection;
        return attribute matches : Boolean =
            if order == PlanningOrderDisposition::saveRetainedCandidate ?
                work.saveIntent->notEmpty() and MatchesAcceptedPlanningCandidate(result.record, work.saveIntent.record) and
                SamePlanningPlan(result.record.plan, work.saveIntent.candidate)
            else if order == PlanningOrderDisposition::inspectAndBuild ?
                MatchesInspectedPlanningResult(result, work)
            else if result.record.plan->notEmpty() or result.record.modelRevision != work.requestedRevision ? false
            else if order == PlanningOrderDisposition::closeUnavailableRevision ? result.details == work.requestedRevision
            else result.record.scenarioSelections == work.selections and
                result.record.unresolvedSelections == work.unresolved and result.record.rulesUsed->isEmpty() and
                (if order == PlanningOrderDisposition::reportUnresolvedSelections ? result.details == work.unresolved
                 else if order == PlanningOrderDisposition::reportRuleBlocker ? result.details == work.blocker
                 else order == PlanningOrderDisposition::recommendRules);
    }
}
