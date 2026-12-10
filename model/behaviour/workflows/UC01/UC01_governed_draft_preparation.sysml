package SysengUC01GovernedDraftPreparation {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengWorkflowContracts::CallerRole;
    private import SysengUC01GovernedDraftCorrelation::*;
    private import SysengUC01GovernedDraftObservations::*;
    private import SysengUC01Stage::*;
    private import SysengUC01Preparation::*;
    private import SysengUC01ReviewSequence::UC01SequenceResult;
    private import SysengUC01GovernedDraftWrite::CommitGovernedDraft;

    action def RunGovernedDraftContinuation {
        doc /* Follow the live stage preparation, independently evaluated rules and
               governed write order inside the existing Design Control occurrence. */
        in item invocation : UC01GovernedDraftInvocation;
        out attribute outcome : UC01Outcome = UC01Outcome::unavailable;
        out attribute reason : String = "authoritative draft, rule or effect evidence is unavailable";
        out item stageEvidence : UC01SequenceResult[0..1];

        action evaluateRules : EvaluateGovernedDraftRules {
            in item :>> invocation = invocation;
            in item :>> reviewCall = readPreparation.reviewCall;
        }
        action prepareEffect : PrepareGovernedDraftEffect {
            in item :>> invocation = invocation;
            in item :>> reviewCall = readPreparation.reviewCall;
            in item :>> ruleEvidence = evaluateRules.rules;
            in item :>> readSet = readPreparation.readSet;
            in attribute :>> designVersion = readPreparation.designVersion;
        }
        action applyEffect : CommitGovernedDraft {
            in item :>> reviewCall = readPreparation.reviewCall;
            in item :>> prepared = prepareEffect.effect;
        }

        first start;
        then action readPreparation : ReadGovernedDraftPreparation {
            in item :>> invocation = invocation;
        }
        then decide preparationEvidence;
        if invocation.caller.role == CallerRole::agent and HasText(invocation.agentAttemptId) and
            readPreparation.readSet->notEmpty() and readPreparation.designVersion->notEmpty() and
            SameDraftExchange(invocation.preparation.exchange, readPreparation.readSet.request.exchange) and
            invocation.proposal.stageName == invocation.preparation.stageName and
            invocation.proposal.stageName == readPreparation.readSet.currentStage and
            invocation.caller.projectId == readPreparation.readSet.base.scope.projectId and
            invocation.proposal.baseRevision == readPreparation.readSet.base.scope.snapshotId and
            readPreparation.reviewCall->notEmpty() and
            readPreparation.reviewCall.expectedStage == readPreparation.readSet.currentStage and
            SameDraftPredecessor(readPreparation.reviewCall.plan.prior, readPreparation.readSet.predecessor) and
            readPreparation.reviewCall.plan.edit->notEmpty() and
            readPreparation.reviewCall.plan.reply->isEmpty() and
            readPreparation.pendingStages->notEmpty() and
            readPreparation.pendingStages#(1) == readPreparation.reviewCall.expectedStage then checkPreparedStage;
        else done;

        action checkPreparedStage {
            assign reason := DraftPreparationBlocker(readPreparation.reviewCall);
            if reason != "" {
                assign outcome := UC01Outcome::blocked;
            } else {
                assign reason := StageQuestion(readPreparation.reviewCall.plan.discussion);
                if reason != "" {
                    assign outcome := UC01Outcome::question;
                } else {
                    assign reason := "complete current edit rule or effect evidence is unavailable";
                }
            }
        }
        succession first checkPreparedStage then preparationRoute;
        decide preparationRoute;
        if outcome == UC01Outcome::unavailable then evaluateRules;
        else done;
        succession first evaluateRules then ruleRoute;
        decide ruleRoute;
        if not HasCurrentDraftRuleEvidence(invocation, evaluateRules.rules) then done;
        if HasCurrentDraftRuleEvidence(invocation, evaluateRules.rules) and evaluateRules.rules.rules.hasAllowRule and
            evaluateRules.rules.rules.prohibitions->forAll {
                in ruleId : String;
                evaluateRules.rules.rules.exceptions->includes(ruleId)
            } then prepareEffect;
        else denyEdit;
        action denyEdit {
            assign outcome := UC01Outcome::rejected;
            assign reason := if evaluateRules.rules.rules.hasAllowRule ?
                "a matching prohibition has no applicable exception" else "no applicable allow rule";
        } then done;
        succession first prepareEffect then effectRoute;
        decide effectRoute;
        if prepareEffect.effect->notEmpty() and
            MatchesPreparedDraftEffect(prepareEffect.effect, readPreparation.reviewCall,
                readPreparation.readSet, readPreparation.designVersion, evaluateRules.rules) then applyEffect;
        else done;
        succession first applyEffect then retainResult;
        action retainResult {
            assign outcome := applyEffect.outcome;
            assign reason := applyEffect.reason;
            assign stageEvidence := DraftStageEvidence(readPreparation.reviewCall,
                readPreparation.pendingStages, applyEffect.stageReview);
        } then done;
    }
}
