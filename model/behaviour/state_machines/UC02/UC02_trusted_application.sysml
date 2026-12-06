package SysengUC02TrustedApplication {
    private import SequenceFunctions::*;
    private import SysengUC02TrustedAcceptance::JudgeTrustedPlanningSettlement;
    private import SysengUC02TrustedSelection::MatchesSelectedPlanningResult;
    private import SysengUC02TrustedEvents::TrustedPlanningOutcomeObserved;
    private import SysengUC02TrustedEvaluation::TrustedPlanningEvaluation;
    private import SysengUC02TrustedSettlement::*;

    abstract state def TrustedPlanningApplication :> TrustedPlanningEvaluation {
        doc /* Observe the exact selected operation once. A matching but
               inconclusive effect keeps the prior state and blocks replay. */
        ref item observedOutcome : TrustedPlanningOutcomeObserved[0..1];
        state awaitingTrustedOutcome;
        state reconcilingTrustedEffect;
        state applyingTrustedOutcome {
            entry action retainOutcome {
                first start;
                then action reconcile {
                    assign trustedSettlement := JudgeTrustedPlanningSettlement(trustedOrder,
                        trustedCall.authenticatedCaller, trustedCall.requestIdentity, observedOutcome.evidence,
                        if lastAccepted->isEmpty() or lastAccepted.record->isEmpty() ? () else lastAccepted.record.plan);
                    if trustedSettlement == PlanningSettlement::acceptOpen or
                       trustedSettlement == PlanningSettlement::acceptClosed {
                        if observedOutcome.acceptedStateIdentity->isEmpty() or observedOutcome.acceptedStateIdentity == "" or
                            not MatchesSelectedPlanningResult(trustedOrder, observedOutcome.evidence.reply, selectedWork) {
                            assign trustedSettlement := PlanningSettlement::effectUnresolved;
                        } else {
                            assign lastAccepted := observedOutcome.evidence.reply;
                            assign acceptedIdentity := observedOutcome.acceptedStateIdentity;
                            if selectedWork.pin->notEmpty() { assign acceptedPin := selectedWork.pin; }
                            assign latestReply := observedOutcome.evidence.reply;
                        }
                    }
                    if trustedSettlement == PlanningSettlement::retainReplyOnly {
                        assign latestReply := observedOutcome.evidence.reply;
                    }
                }
                then done;
            }
        }

        transition observedTrustedOutcome first awaitingTrustedOutcome accept observation : TrustedPlanningOutcomeObserved
            if observation.invocationId == trustedCall.invocationId and observation.evidence.boundToAdmittedInvocation and
                (selectedWork.saveIntent->isEmpty() or observation.evidence.observation != PlanningEffectObservation::domainReply)
            do action { assign observedOutcome := observation; } then applyingTrustedOutcome;
        transition observedRecoveredOutcome first reconcilingTrustedEffect accept observation : TrustedPlanningOutcomeObserved
            if observation.invocationId == trustedCall.invocationId and observation.evidence.boundToAdmittedInvocation and
                (selectedWork.saveIntent->isEmpty() or
                 (observation.evidence.observation != PlanningEffectObservation::abortedBeforeEffect and
                  observation.evidence.observation != PlanningEffectObservation::domainReply))
            do action { assign observedOutcome := observation; } then applyingTrustedOutcome;
        transition keepEffectUnresolved first applyingTrustedOutcome
            if trustedSettlement == PlanningSettlement::effectUnresolved then reconcilingTrustedEffect;
    }
}
