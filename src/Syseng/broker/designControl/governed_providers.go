package designcontrol

import (
	"context"
	"crypto/rand"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

func (r *draftRun) bindPreparation(p modelruntime.Providers) {
	site, callback := BindSysengUC01GovernedDraftPreparationRunGovernedDraftContinuationReadPreparationProvider(
		func(ctx context.Context, in SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationReadPreparationProviderInput) (SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationReadPreparationProviderOutput, error) {
			var out SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationReadPreparationProviderOutput
			if !sameScenarioWireValue(in.Invocation, r.event) {
				return out, errDesignUnavailable
			}
			out.ReadSet = &r.head.Read
			out.ReviewCall = &r.call
			out.DesignVersion = &r.head.Version
			out.PendingStages = r.head.Read.Schedule.PendingStages
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01GovernedDraftPreparationRunGovernedDraftContinuationEvaluateRulesProvider(
		func(ctx context.Context, in SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationEvaluateRulesProviderInput) (SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationEvaluateRulesProviderOutput, error) {
			var out SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationEvaluateRulesProviderOutput
			if !sameScenarioWireValue(in.Invocation, r.event) || !sameScenarioWireValue(in.ReviewCall, r.call) {
				return out, errDesignUnavailable
			}
			x := r.exchange()
			id, rules, err := r.records.DraftRules(ctx, r.attempt, r.work.Work, r.check())
			if err != nil {
				return out, err
			}
			r.rules = bc.UC01DraftRuleEvidence{Authority: id, Rules: rules, AgentAttemptId: r.attempt.AttemptId, PolicyRead: x, AffectedWork: r.affected}
			out.Rules = &r.rules
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01GovernedDraftPreparationRunGovernedDraftContinuationPrepareEffectProvider(
		func(ctx context.Context, in SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationPrepareEffectProviderInput) (SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationPrepareEffectProviderOutput, error) {
			var out SysengUC01GovernedDraftPreparationRunGovernedDraftContinuationPrepareEffectProviderOutput
			if !sameScenarioWireValue(in.Invocation, r.event) || !sameScenarioWireValue(in.ReviewCall, r.call) || !sameScenarioWireValue(in.ReadSet, r.head.Read) || !sameScenarioWireValue(in.RuleEvidence, r.rules) || in.DesignVersion != r.head.Version {
				return out, errDesignUnavailable
			}
			if !r.prepareEffect() {
				return out, errDesignUnavailable
			}
			out.Effect = &r.effect
			return out, nil
		})
	p[site] = callback
}

func (r *draftRun) prepareEffect() bool {
	o := r.work
	next := o.Reassessed
	if next == nil {
		ledger, ok := designwork.WorkingSuccessor(r.head.Ledger, o)
		if !ok {
			return false
		}
		next = &ledger
	}
	v := r.call.Plan.Validation
	binding := bc.UC01DraftEffectBinding{Preparation: r.event.Preparation.Exchange, Candidate: o.Work.Candidate, Successor: o.Draft.Revision, Validation: bc.UC01DraftValidationIdentity{AttemptId: v.AttemptId, Sequence: v.Sequence}, RuleEvidence: r.rules}
	r.effect.Staged = bc.StagedEffect{EffectId: rand.Text(), Kind: bc.EffectKindUpdateProject, Target: r.attempt.Caller.ProjectId, DraftUpdate: &binding}
	u := bc.ProjectRecordUpdate{Caller: r.attempt.Caller, Design: next, DraftRuleAuthority: &r.rules.Authority, WorkingDraftSourceCommit: &o.Commit}
	if o.Reassessment != nil {
		u.ScenarioUpdates = o.Reassessment.ScenarioUpdates
	}
	r.effect.RecordUpdate = u
	return true
}
func (r *draftRun) bindCommit(p modelruntime.Providers) {
	site, callback := BindSysengUC01GovernedDraftWriteCommitGovernedDraftCommitProvider(
		func(ctx context.Context, in SysengUC01GovernedDraftWriteCommitGovernedDraftCommitProviderInput) (SysengUC01GovernedDraftWriteCommitGovernedDraftCommitProviderOutput, error) {
			var out SysengUC01GovernedDraftWriteCommitGovernedDraftCommitProviderOutput
			if !sameScenarioWireValue(in.Staged, r.effect.Staged) || !sameScenarioWireValue(in.RecordUpdate, r.effect.RecordUpdate) {
				return out, errDesignUnavailable
			}
			key, err := r.admission.Forward(in.Staged, in.RecordUpdate)
			if err != nil {
				return out, err
			}
			update := r.effect.RecordUpdate
			update.DraftWrite = key
			r.receipt.Write = bc.UC01DraftWriteDispositionUnknown
			original := *key
			receipt, writeErr := r.records.CommitObserved(ctx, r.attempt, r.work, *r.effect.Staged.DraftUpdate, update, r.check)
			if !r.matchesReceipt(receipt, original) {
				return out, errDesignUnavailable
			}
			r.receipt, r.writeErr = receipt, writeErr
			out.Receipt = &bc.StagedEffectReceipt{EffectId: original.EffectId, Outcome: "effect produced", DraftUpdate: &r.receipt}
			if r.receipt.Write == bc.UC01DraftWriteDispositionNoAttempt && errors.Is(r.writeErr, designwork.ErrDraftPermissionDenied) {
				out.Receipt.Outcome = "independent denial"
				out.Receipt.DraftUpdate = nil
			}
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01GovernedDraftWriteCommitGovernedDraftReadCommittedProvider(
		func(ctx context.Context, in SysengUC01GovernedDraftWriteCommitGovernedDraftReadCommittedProviderInput) (SysengUC01GovernedDraftWriteCommitGovernedDraftReadCommittedProviderOutput, error) {
			var out SysengUC01GovernedDraftWriteCommitGovernedDraftReadCommittedProviderOutput
			if !sameScenarioWireValue(in.Receipt, r.receipt) || !sameScenarioWireValue(in.ReviewCall, r.call) || r.receipt.CommittedDesignVersion == nil || r.receipt.Write != bc.UC01DraftWriteDispositionCommitted {
				return out, errDesignUnavailable
			}
			source, ledger, err := r.records.ReadCommitted(ctx, r.attempt, r.work.Draft.DraftId, r.receipt, r.check())
			if err != nil {
				return out, err
			}
			if !sameScenarioWireValue(source, &r.work.Commit.Source) || !sameScenarioWireValue(&ledger, r.effect.RecordUpdate.Design) {
				return out, errDesignUnavailable
			}
			r.source = *source
			stage := owner.UC01StageReview{Outcome: api.UC01OutcomeBlocked, Current: ledger, EditEvidence: &owner.UC01EditResult{Committed: true, Outcome: api.UC01OutcomeAccepted}}
			if r.work.Reassessment != nil {
				stage.AffectedStages = r.work.Reassessment.AffectedStages
			}
			r.settled = owner.UC01SettledDraftReview{DesignVersion: *r.receipt.CommittedDesignVersion, Candidate: r.work.Draft, Review: stage}
			out.Settled = &r.settled
			return out, nil
		})
	p[site] = callback
}

func (r *draftRun) matchesReceipt(receipt bc.UC01DraftEffectReceipt, key bc.UC01DraftWriteKey) bool {
	if receipt.RecordWrite == nil || *receipt.RecordWrite != key || !sameScenarioWireValue(&receipt.ProposedEffect, r.effect.Staged.DraftUpdate) {
		return false
	}
	v := receipt.CommittedDesignVersion
	switch receipt.Write {
	case bc.UC01DraftWriteDispositionCommitted:
		return v != nil && identified(*v) && *v != r.head.Version
	case bc.UC01DraftWriteDispositionNoAttempt, bc.UC01DraftWriteDispositionUnknown, bc.UC01DraftWriteDispositionFailed:
		return v == nil
	}
	return false
}
