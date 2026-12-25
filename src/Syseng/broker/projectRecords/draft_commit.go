package projectRecords

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// DraftWriter is explicitly composed by the broker with the protected
// deployment anchor. Ordinary ProjectRecordUpdate cannot invoke it.
type DraftWriter struct {
	Store  *PolicyStore
	Path   string
	Anchor DraftRuleAnchor
}

// DraftObservation is supplied by the trusted Design observer, never decoded
// from an agent request. The source and affected work must be one snapshot.
type DraftObservation = designwork.Observation

type preparedDraft struct {
	Attempt     api.AgentAttempt
	Observation DraftObservation
	Authority   bc.UC01DraftPolicyIdentity
	Effect      *bc.UC01DraftEffectReceipt
	Ledger      *bc.UC01ReviewLedger
}

func (w DraftWriter) fence(ctx context.Context, a api.AgentAttempt, check firstCheck, use func(*sql.Tx) error) error {
	if !w.accepts(a) {
		return errDraftDenied
	}
	return w.Store.firstFence(ctx, a, check, use)
}

func (w DraftWriter) accepts(a api.AgentAttempt) bool {
	return w.Store != nil && a.Operation == "syseng_design" && a.Caller.ProjectId == w.Anchor.Project && a.Caller.Role == api.CallerRoleAgent
}

func (w DraftWriter) Prepare(ctx context.Context, a api.AgentAttempt, o DraftObservation, check firstCheck) (*preparedDraft, error) {
	raw, err := encode(preparedDraft{Attempt: a, Observation: o})
	if err != nil {
		return nil, err
	}
	p, err := decode[preparedDraft](raw)
	if err != nil || !consistentDraft(p.Observation) {
		return nil, errDraftDenied
	}
	err = w.fence(ctx, a, check, func(tx *sql.Tx) error {
		id, err := w.authorize(ctx, tx, p.Observation.Work, nil)
		p.Authority = id
		return err
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func consistentDraft(o DraftObservation) bool {
	s, d, c := o.Commit.Source, o.Draft, o.Work.Candidate
	raw, err := json.Marshal(s.Overlay)
	if err != nil || draftDigest(raw) != c.Fingerprint {
		return false
	}
	return validDraftIdentity(d.DraftId) && validDraftIdentity(d.Revision.RevisionKey) && validDraftIdentity(c.Fingerprint) &&
		d.InputsObserved && s.Revision == d.Revision && s.Base == c.Base && s.Revision.StageName == c.StageName &&
		s.Revision.Fingerprint == c.Fingerprint && len(s.Overlay) > 0 && len(d.Slices) > 0 && len(o.Work.TouchedSlices) > 0 &&
		slices.Equal(d.Slices, o.Work.CandidateSlices) && slices.Equal(d.Inputs, s.ObservedInputs) && slices.Equal(d.Inputs, o.Work.ReadInputs)
}

func (w DraftWriter) authorize(ctx context.Context, tx *sql.Tx, work bc.UC01AffectedDraft, effect *bc.UC01DraftEffectReceipt) (bc.UC01DraftPolicyIdentity, error) {
	id, r, err := currentDraftRules(ctx, tx, w.Path, w.Anchor, work)
	if effect != nil && !sameScenarioValue(effect.ProposedEffect.RuleEvidence.Rules, r) {
		return id, errDraftDenied
	}
	if err != nil || !draftAllowed(r) {
		if err != nil {
			return id, errDraftDenied
		}
		return id, designwork.ErrDraftPermissionDenied
	}
	pending, err := readRecord[draftSettlement](ctx, tx, w.Anchor.Project, "", "", pendingDraft, "current")
	if err != nil || pending != nil {
		return id, errDraftDenied
	}
	return id, nil
}

func (w DraftWriter) Commit(ctx context.Context, a api.AgentAttempt, p *preparedDraft, check firstCheck) error {
	_, err := w.commitWithDisposition(ctx, a, p, check)
	return err
}

func (w DraftWriter) commitWithDisposition(ctx context.Context, a api.AgentAttempt, p *preparedDraft, check firstCheck) (bc.UC01DraftWriteDisposition, error) {
	return w.commitWithDispositionUsing(ctx, a, p, check, nil)
}

func (w DraftWriter) commitWithDispositionUsing(ctx context.Context, a api.AgentAttempt, p *preparedDraft, check firstCheck, finish func(*draftWriteTracker) error) (bc.UC01DraftWriteDisposition, error) {
	return w.commitVersion(ctx, a, p, check, finish, rand.Text())
}

func (w DraftWriter) commitVersion(ctx context.Context, a api.AgentAttempt, p *preparedDraft, check firstCheck, finish func(*draftWriteTracker) error, version string) (bc.UC01DraftWriteDisposition, error) {
	if p == nil || !reflect.DeepEqual(a, p.Attempt) {
		return bc.UC01DraftWriteDispositionNoAttempt, errDraftDenied
	}
	if !w.accepts(a) {
		return bc.UC01DraftWriteDispositionNoAttempt, errDraftDenied
	}
	return w.Store.firstFenceDraft(ctx, a, check, func(write *draftWriteTracker) error {
		// The prepared value contains mutable slices. Recheck the bytes that
		// will be persisted under the same fence as the current rule lookup.
		if !consistentDraft(p.Observation) {
			return errDraftDenied
		}
		id, err := w.authorize(ctx, write.tx, p.Observation.Work, p.Effect)
		if id != p.Authority {
			return errDraftDenied
		}
		if err != nil {
			return err
		}
		if p.Effect != nil {
			current, err := readRecord[bc.UC01ReviewLedger](ctx, write.tx, a.Caller.ProjectId, "", "", designRecord, "current")
			validation := p.Effect.ProposedEffect.Validation
			if err != nil || current == nil || validation.Sequence <= current.LastValidationSequence || slices.Contains(current.AttemptIds, validation.AttemptId) {
				return errDraftDenied
			}
		}
		return persistDraft(ctx, write, *p, version)
	}, finish)
}
