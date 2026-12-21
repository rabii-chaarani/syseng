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
	s := w.Store
	p, stage := caller.ProjectId, target.Revision.StageName
	if s == nil || caller.Role != api.CallerRoleEngineer || !validDraftIdentity(caller.PrincipalId) || p != w.Anchor.Project || !validDraftIdentity(target.AttemptId) || !validDraftIdentity(target.ScenarioId) {
		return nil, errDraftDenied
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.live || s.db == nil {
		return nil, errDraftDenied
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	record, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, tx, p, "", "", scenarioReviewKind, stage)
	if err != nil || record == nil || record.Accepted == nil || record.Accepted.Verified.Terms.Request.ScenarioName != target.ScenarioId {
		return nil, errDraftDenied
	}
	src, err := readRecord[bc.UC01WorkingDraftSource](ctx, tx, p, "", "", draftSource, stage)
	if err != nil || src == nil || src.Revision != target.Revision || !validScenario(record, *src) {
		return nil, errDraftDenied
	}
	id, _, err := currentDraftRules(ctx, tx, w.Path, w.Anchor, bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: src.Base}})
	if err != nil || id.EngineerPrincipalId != record.Review.Reviewer.PrincipalId {
		return nil, errDraftDenied
	}
	ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, p, "", "", designRecord, "current")
	if err != nil || ledger == nil || slices.Contains(ledger.Revalidate, stage) || !slices.ContainsFunc(ledger.Working, func(d api.UC01Draft) bool { return sameScenarioValue(d, record.Review.Offer.Draft) }) {
		return nil, errDraftDenied
	}
	for _, input := range src.ObservedInputs {
		if slices.Contains(ledger.Revalidate, input.StageName) || !slices.ContainsFunc(ledger.Approved, func(a bc.UC01ApprovedDraft) bool { return a.ReviewedOffer.Draft.Revision == input }) {
			return nil, errDraftDenied
		}
	}
	return record, nil
}
