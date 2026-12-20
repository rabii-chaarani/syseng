package SysengUC01GovernedDraftCorrelation {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::*;
    private import SysengWorkflowDispatchInterface::*;
    private import SysengRecordsInterface::ProjectRecordUpdate;
    private import SysengUC01Drafts::*;
    private import SysengUC01DraftPolicyInterface::UC01DraftPolicyIdentity;
    private import SysengUC01DraftEffectInterface::*;
    private import SysengUC01DraftPreparationInterface::UC01DraftReadSet;
    private import SysengUC01Stage::*;
    private import SysengUC01ReviewSequence::UC01SequenceResult;
    private import SysengUC01ReviewSequence::PendingAfterReview;

    item def UC01PreparedDraftEffect {
        doc /* Design Control's proposed effect and exact paired Records update. The
               gateway supplies the authoritative write identity only when it forwards. */
        item staged : StagedEffect;
        item recordUpdate : ProjectRecordUpdate;
    }

    calc def SameDraftExchange {
        doc /* Establish the same request within one authenticated invocation. */
        in ref left : EvidenceExchange;
        in ref right : EvidenceExchange;
        return attribute matches : Boolean = HasText(left.invocationId) and HasText(left.requestId) and
            left.invocationId == right.invocationId and left.requestId == right.requestId;
    }

    calc def SameDraftAuthority {
        doc /* Rule material, protected enrollment and activation must all match. */
        in ref left : UC01DraftPolicyIdentity;
        in ref right : UC01DraftPolicyIdentity;
        return attribute matches : Boolean = left.projectId == right.projectId and
            left.engineerPrincipalId == right.engineerPrincipalId and left.enrollmentId == right.enrollmentId and
            left.activationId == right.activationId and left.policyId == right.policyId and
            left.policyRevision == right.policyRevision and
            left.revisionScopeFingerprint == right.revisionScopeFingerprint and
            left.ruleContentFingerprint == right.ruleContentFingerprint;
    }

    calc def SameDraftBinding {
        doc /* Bind the receipt to the full prepared evaluation, candidate and attempt. */
        in ref left : UC01DraftEffectBinding;
        in ref right : UC01DraftEffectBinding;
        return attribute matches : Boolean = SameDraftExchange(left.preparation, right.preparation) and
            SameRevision(left.successor, right.successor) and left.candidate.stageName == right.candidate.stageName and
            left.candidate.fingerprint == right.candidate.fingerprint and
            left.candidate.base.scope.projectId == right.candidate.base.scope.projectId and
            left.candidate.base.scope.snapshotId == right.candidate.base.scope.snapshotId and
            left.candidate.base.modelEntry == right.candidate.base.modelEntry and
            left.validation.attemptId == right.validation.attemptId and left.validation.sequence == right.validation.sequence and
            left.ruleEvidence.agentAttemptId == right.ruleEvidence.agentAttemptId and
            SameDraftExchange(left.ruleEvidence.policyRead, right.ruleEvidence.policyRead) and
            SameDraftExchange(left.ruleEvidence.affectedWork, right.ruleEvidence.affectedWork) and
            SameDraftAuthority(left.ruleEvidence.authority, right.ruleEvidence.authority) and
            left.ruleEvidence.rules.hasAllowRule == right.ruleEvidence.rules.hasAllowRule and
            left.ruleEvidence.rules.prohibitions == right.ruleEvidence.rules.prohibitions and
            left.ruleEvidence.rules.exceptions == right.ruleEvidence.rules.exceptions;
    }

    calc def SameDraftPredecessor {
        doc /* An absent predecessor is authoritative only when both sides attest it. */
        in ref left : UC01RevisionBinding[0..1];
        in ref right : UC01RevisionBinding[0..1];
        return attribute matches : Boolean = if left->isEmpty() ? right->isEmpty()
            else right->notEmpty() and SameRevision(left, right);
    }

    calc def MatchesPreparedDraftEffect {
        doc /* Pair the owned staged effect with the exact proposed Records successor and preparation. */
        in ref prepared : UC01PreparedDraftEffect;
        in ref call : UC01ReviewCall;
        in ref readSet : UC01DraftReadSet;
        in attribute designVersion : String;
        in ref rules : UC01DraftRuleEvidence;
        ref proposalBinding : UC01DraftEffectBinding[0..1] = prepared.staged.draftUpdate;
        ref sourceUpdate : SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSourceCommit[0..1] =
            prepared.recordUpdate.workingDraftSourceCommit;
        return attribute matches : Boolean = prepared.staged.kind == EffectKind::updateProject and
            HasText(prepared.staged.effectId) and proposalBinding->notEmpty() and sourceUpdate->notEmpty() and
            prepared.recordUpdate.design->notEmpty() and prepared.recordUpdate.draftRuleAuthority->notEmpty() and
            SameDraftAuthority(prepared.recordUpdate.draftRuleAuthority, rules.authority) and
            SameDraftAuthority(proposalBinding.ruleEvidence.authority, rules.authority) and
            SameDraftExchange(proposalBinding.ruleEvidence.policyRead, rules.policyRead) and
            SameDraftExchange(proposalBinding.ruleEvidence.affectedWork, rules.affectedWork) and
            proposalBinding.ruleEvidence.agentAttemptId == rules.agentAttemptId and
            SameDraftExchange(proposalBinding.preparation, readSet.request.exchange) and
            prepared.recordUpdate.caller.projectId == readSet.base.scope.projectId and
            prepared.recordUpdate.caller.role == CallerRole::agent and
            proposalBinding.candidate.stageName == readSet.currentStage and
            proposalBinding.candidate.fingerprint == call.plan.candidate.revision.fingerprint and
            proposalBinding.validation.attemptId == call.plan.validation.attemptId and
            proposalBinding.validation.sequence == call.plan.validation.sequence and
            SameRevision(proposalBinding.successor, call.plan.candidate.revision) and
            SameRevision(proposalBinding.successor, sourceUpdate.source.revision) and
            sourceUpdate.expectedDesignVersion == designVersion and
            SameDraftPredecessor(sourceUpdate.expectedPrevious, readSet.predecessor);
    }

    calc def MatchesDraftWriteDisposition {
        doc /* Validate an exact failed or refused Records write observation. */
        in ref prepared : UC01PreparedDraftEffect;
        in ref receipt : StagedEffectReceipt;
        in attribute disposition : UC01DraftWriteDisposition;
        return attribute matches : Boolean = HasText(prepared.staged.effectId) and
            receipt.effectId == prepared.staged.effectId and receipt.outcome == "effect produced" and
            receipt.draftUpdate->notEmpty() and
            receipt.draftUpdate.write == disposition and receipt.draftUpdate.committedDesignVersion->isEmpty() and
            receipt.draftUpdate.recordWrite->notEmpty() and
            receipt.draftUpdate.recordWrite.effectId == prepared.staged.effectId and
            receipt.draftUpdate.recordWrite.exchange.invocationId == prepared.staged.draftUpdate.preparation.invocationId and
            SameDraftBinding(prepared.staged.draftUpdate, receipt.draftUpdate.proposedEffect);
    }

    calc def MatchesCommittedDraftReceipt {
        doc /* Confirm only the exact settlement of the one gated Records write. */
        in ref prepared : UC01PreparedDraftEffect;
        in ref receipt : StagedEffectReceipt;
        return attribute matches : Boolean = HasText(prepared.staged.effectId) and
            receipt.effectId == prepared.staged.effectId and receipt.outcome == "effect produced" and
            receipt.draftUpdate->notEmpty() and
            receipt.draftUpdate.write == UC01DraftWriteDisposition::committed and
            receipt.draftUpdate.recordWrite->notEmpty() and receipt.draftUpdate.committedDesignVersion->notEmpty() and
            receipt.draftUpdate.recordWrite.effectId == prepared.staged.effectId and
            receipt.draftUpdate.recordWrite.exchange.invocationId == prepared.staged.draftUpdate.preparation.invocationId and
            SameDraftBinding(prepared.staged.draftUpdate, receipt.draftUpdate.proposedEffect);
    }

    calc def DraftStageEvidence {
        doc /* Project only an actual stage review, preserving the current ledger and pending work. */
        in ref call : UC01ReviewCall;
        in attribute pending : String[*] ordered;
        in ref review : UC01StageReview[0..1];
        return item stageEvidence : UC01SequenceResult[0..1] = if review->isEmpty() ? () else
            new UC01SequenceResult(outcome = review.outcome, reason = review.reason, ledger = review.current,
                pending = PendingAfterReview(call.order, pending, review.affectedStages,
                    if review.outcome == UC01Outcome::accepted ? call.expectedStage else ""),
                lastReview = review, feedback = ());
    }
}
