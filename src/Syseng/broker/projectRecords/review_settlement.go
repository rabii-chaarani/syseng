package projectRecords

import (
	"context"
	"errors"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// SettleOrdinaryReview locks the current ledger and Design Control's private
// presentation state together. A nil next state leaves both records unchanged.
// The callback must not re-enter Records.
func (s *PolicyStore) SettleOrdinaryReview(ctx context.Context, caller api.AuthenticatedCaller, attempt string,
	apply func(*bc.UC01ReviewLedger, []byte) ([]byte, error)) error {
	if caller.Role != api.CallerRoleEngineer || caller.PrincipalId == "" || caller.ProjectId == "" || attempt == "" || apply == nil {
		return errors.New("invalid review scope")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil {
		return errors.New("review records closed")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	project := caller.ProjectId
	ledger, err := readRecord[bc.UC01ReviewLedger](ctx, tx, project, "", "", designRecord, "current")
	if err != nil {
		return err
	}
	if ledger == nil || !slices.Contains(ledger.AttemptIds, attempt) {
		return errors.New("review attempt is not registered")
	}
	const kind = "uc01-review"
	old, err := readRecord[[]byte](ctx, tx, project, "", "", kind, attempt)
	if err != nil {
		return err
	}
	var previous []byte
	if old != nil {
		previous = *old
	}
	next, err := apply(ledger, previous)
	if err != nil || next == nil {
		return err
	}
	if err := saveOrdinaryDesign(ctx, tx, project, ledger); err != nil {
		return err
	}
	payload, err := encode(next)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO project_records(project_id,principal_id,role,record_type,record_key,payload)
 VALUES (?,'','',?,?,?) ON CONFLICT(project_id,principal_id,role,record_type,record_key)
 DO UPDATE SET payload=excluded.payload`, project, kind, attempt, payload); err != nil {
		return err
	}
	return tx.Commit()
}
