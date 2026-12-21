package projectRecords

import (
	"context"
	"database/sql"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ReadScenarioAgreement reads one live, accepted project record. It confers
// no launch authority and must be called on the protected engineer lane.
func (w DraftWriter) ReadScenarioAgreement(ctx context.Context, caller api.AuthenticatedCaller, target bc.UC01EarlyTarget) (*bc.UC01ScenarioAgreementRecord, error) {
	var result *bc.UC01ScenarioAgreementRecord
	err := w.WithScenarioAgreement(ctx, caller, target, func(r *bc.UC01ScenarioAgreementRecord) error {
		result = r
		return nil
	})
	return result, err
}

// WithScenarioAgreement holds the managed SQLite transaction across the
// final comparison and entry. The callback must not reenter this store.
func (w DraftWriter) WithScenarioAgreement(ctx context.Context, caller api.AuthenticatedCaller, target bc.UC01EarlyTarget, use func(*bc.UC01ScenarioAgreementRecord) error) error {
	s := w.Store
	p, stage := caller.ProjectId, target.Revision.StageName
	if use == nil || s == nil || caller.Role != api.CallerRoleEngineer || !validDraftIdentity(caller.PrincipalId) || p != w.Anchor.Project || !validDraftIdentity(target.AttemptId) || !validDraftIdentity(target.ScenarioId) {
		return errDraftDenied
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.live || s.db == nil {
		return errDraftDenied
	}
	// Waiting for the connection and all reads remain cancellable. The
	// transaction itself must survive cancellation until the guarded
	// runner has acknowledged termination and use has returned.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	tx, err := conn.BeginTx(context.WithoutCancel(ctx), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, tx, p, "", "", scenarioReviewKind, stage)
	if err != nil || record == nil || record.Accepted == nil || record.Accepted.Verified.Terms.Request.ScenarioName != target.ScenarioId {
		return errDraftDenied
	}
	src, err := readRecord[bc.UC01WorkingDraftSource](ctx, tx, p, "", "", draftSource, stage)
	if err != nil || src == nil || src.Revision != target.Revision || !validScenario(record, *src) {
		return errDraftDenied
	}
	id, _, err := currentDraftRules(ctx, tx, w.Path, w.Anchor, bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: src.Base}})
	if err != nil || id.EngineerPrincipalId != record.Review.Reviewer.PrincipalId {
		return errDraftDenied
	}
	ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, p, "", "", designRecord, "current")
	if err != nil || ledger == nil || slices.Contains(ledger.Revalidate, stage) || !slices.ContainsFunc(ledger.Working, func(d api.UC01Draft) bool { return sameScenarioValue(d, record.Review.Offer.Draft) }) {
		return errDraftDenied
	}
	for _, input := range src.ObservedInputs {
		if slices.Contains(ledger.Revalidate, input.StageName) || !slices.ContainsFunc(ledger.Approved, func(a bc.UC01ApprovedDraft) bool { return a.ReviewedOffer.Draft.Revision == input }) {
			return errDraftDenied
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return use(record)
}
