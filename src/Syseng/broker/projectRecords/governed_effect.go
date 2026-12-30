package projectRecords

import (
	"context"
	"crypto/rand"
	"database/sql"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (w DraftWriter) DraftRules(ctx context.Context, a api.AgentAttempt, work bc.UC01AffectedDraft, check firstCheck) (id bc.UC01DraftPolicyIdentity, rules bc.UC01EditRules, err error) {
	err = w.fence(ctx, a, check, func(tx *sql.Tx) error {
		var readErr error
		id, rules, readErr = currentDraftRules(ctx, tx, w.Path, w.Anchor, work)
		return readErr
	})
	return
}

// CommitObserved persists the original Gateway write key and proposed validation
// identity with the draft. Only a successful transaction exposes its version.
func (w DraftWriter) CommitObserved(ctx context.Context, a api.AgentAttempt, o DraftObservation, binding bc.UC01DraftEffectBinding, update bc.ProjectRecordUpdate, check func() firstCheck) (bc.UC01DraftEffectReceipt, error) {
	receipt := bc.UC01DraftEffectReceipt{Write: bc.UC01DraftWriteDispositionNoAttempt, ProposedEffect: binding, RecordWrite: update.DraftWrite}
	key := update.DraftWrite
	if check == nil || key == nil || update.Design == nil || !validDraftIdentity(key.EffectId) ||
		!validDraftIdentity(binding.Validation.AttemptId) || binding.Validation.Sequence < 1 ||
		!validDraftIdentity(binding.Preparation.InvocationId) || binding.RuleEvidence.AgentAttemptId != a.AttemptId ||
		binding.Candidate != o.Work.Candidate || binding.Successor != o.Draft.Revision {
		return receipt, errDraftDenied
	}
	expected := bc.ProjectRecordUpdate{Caller: a.Caller, Design: update.Design, DraftRuleAuthority: &binding.RuleEvidence.Authority, WorkingDraftSourceCommit: &o.Commit, DraftWrite: key}
	if o.Reassessment != nil {
		expected.ScenarioUpdates = o.Reassessment.ScenarioUpdates
	}
	if !sameScenarioValue(expected, update) {
		return receipt, errDraftDenied
	}
	seen := map[string]bool{}
	for _, x := range []bc.EvidenceExchange{binding.Preparation, binding.RuleEvidence.PolicyRead, binding.RuleEvidence.AffectedWork, key.Exchange} {
		if x.InvocationId != binding.Preparation.InvocationId || !validDraftIdentity(x.RequestId) || seen[x.RequestId] {
			return receipt, errDraftDenied
		}
		seen[x.RequestId] = true
	}
	// The observed policy is the preparation authority. A new denying
	// installation cannot supply a verdict for the old proposal.
	raw, err := encode(preparedDraft{Attempt: a, Observation: o, Authority: binding.RuleEvidence.Authority, Effect: &receipt, Ledger: update.Design})
	if err != nil {
		return receipt, err
	}
	p, err := decode[preparedDraft](raw)
	if err != nil || !consistentDraft(p.Observation) || !draftAllowed(binding.RuleEvidence.Rules) {
		return receipt, errDraftDenied
	}
	version := rand.Text()
	committed := *p.Effect
	committed.Write = bc.UC01DraftWriteDispositionCommitted
	committed.CommittedDesignVersion = &version
	p.Effect = &committed
	receipt.Write, err = w.commitVersion(ctx, a, &p, check(), nil, version)
	if receipt.Write == bc.UC01DraftWriteDispositionCommitted {
		return committed, err
	}
	return receipt, err
}

func (w DraftWriter) ReadCommitted(ctx context.Context, a api.AgentAttempt, id string, r bc.UC01DraftEffectReceipt, check firstCheck) (*bc.UC01WorkingDraftSource, bc.UC01ReviewLedger, error) {
	var ledger bc.UC01ReviewLedger
	source, err := w.reconcile(ctx, a, id, check, &r, &ledger)
	return source, ledger, err
}
