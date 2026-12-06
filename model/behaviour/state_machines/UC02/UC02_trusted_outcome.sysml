package SysengUC02TrustedOutcome {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::ImplementationPlan;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Attempt::CallRoute;
    private import SysengUC02EvidenceOrder::PlanningOrderDisposition;
    private import SysengUC02TrustedSettlement::*;
    private import SysengUC02TrustedPlanEquality::SamePlanningPlan;

    calc def ClassifyObservedPlanningResult {
        doc /* A refusal cannot replace accepted state. Save retry eligibility
               requires confirmed failed storage for the retained candidate. */
        in attribute order : PlanningOrderDisposition;
        in item evidence : TrustedPlanningSettlementEvidence;
        in item retainedPlan : ImplementationPlan[0..1];
        ref result : PlanningCallResult = evidence.reply;
        return attribute verdict : PlanningSettlement =
            if order == PlanningOrderDisposition::refuse ?
                if evidence.observation == PlanningEffectObservation::domainReply and
                    result.outcome == "refused" and result.record->isEmpty() and result.returnedPlan->isEmpty() ?
                    PlanningSettlement::retainReplyOnly else PlanningSettlement::effectUnresolved
            else if result.record->isEmpty() ?
                PlanningSettlement::effectUnresolved
            else if result.record.requestId != result.requestId or result.record.callerId != result.recipient ?
                PlanningSettlement::effectUnresolved
            else if evidence.observation == PlanningEffectObservation::domainReply ?
                ClassifyPlanningDomainReply(order, result)
            else if order == PlanningOrderDisposition::saveRetainedCandidate and
                    (retainedPlan->isEmpty() or result.record.plan->isEmpty() or not SamePlanningPlan(result.record.plan, retainedPlan)) ?
                PlanningSettlement::effectUnresolved
            else if order == PlanningOrderDisposition::saveRetainedCandidate or order == PlanningOrderDisposition::inspectAndBuild ?
                if evidence.observation == PlanningEffectObservation::failedSaveConfirmed and
                    not result.record.closed and result.outcome == "saveBlocker" and
                    HasReportableBlocker(evidence) and result.pending == CallRoute::saveRetry and result.record.plan->notEmpty() and result.returnedPlan->isEmpty() ?
                    PlanningSettlement::acceptOpen
                else if evidence.observation == PlanningEffectObservation::savedAndReturnedConfirmed and
                    result.record.closed and result.outcome == "plan" and
                    result.record.plan->notEmpty() and result.returnedPlan->notEmpty() and
                    SamePlanningPlan(result.record.plan, result.returnedPlan) ?
                    PlanningSettlement::acceptClosed else PlanningSettlement::effectUnresolved
            else PlanningSettlement::effectUnresolved;
    }

    calc def ClassifyPlanningDomainReply {
        doc /* Each established blocker retains or closes only the agreed record. */
        in attribute order : PlanningOrderDisposition;
        in item result : PlanningCallResult;
        return attribute verdict : PlanningSettlement =
            if result.returnedPlan->notEmpty() ? PlanningSettlement::effectUnresolved else
            if result.record.closed ?
                if (order == PlanningOrderDisposition::closeUnavailableRevision and result.outcome == "unavailableRevision") or
                   (order == PlanningOrderDisposition::inspectAndBuild and result.outcome == "blockingModelGap") ?
                    PlanningSettlement::acceptClosed else PlanningSettlement::effectUnresolved
            else if (order == PlanningOrderDisposition::reportUnresolvedSelections and
                     result.outcome == "unresolvedSelections" and result.pending == CallRoute::correction) or
                    (order == PlanningOrderDisposition::recommendRules and
                     result.outcome == "configureRules" and result.pending == CallRoute::ruleRetry) or
                    (order == PlanningOrderDisposition::reportRuleBlocker and
                     result.outcome == "ruleBlocker" and result.pending == CallRoute::ruleRetry) ?
                PlanningSettlement::acceptOpen else PlanningSettlement::effectUnresolved;
    }

    calc def HasReportableBlocker {
        doc /* Match independently assessed content to an original detail
               from this invocation's attributed failed-save receipt. */
        in item evidence : TrustedPlanningSettlementEvidence;
        return attribute reportable : Boolean =
            if evidence.reportableBlocker->isEmpty() ? false else
            evidence.reportableBlocker.boundToReviewedReceipt and evidence.reportableBlocker.originalText != "" and
            evidence.reply.details->includes(evidence.reportableBlocker.originalText);
    }
}
