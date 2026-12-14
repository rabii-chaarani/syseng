package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var errFirstState = errors.New("first Needs eligibility is unestablished")

// Use the live policy pool's immediate transaction; nesting WithCurrentPolicy
// would deadlock the single connection and split the compare from the write.
func (s *PolicyStore) firstFence(ctx context.Context, a api.AgentAttempt, check firstCheck, use func(*sql.Tx) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || !s.live || !s.authorizedAttempt(a) {
		return errFirstState
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = firstPolicy(ctx, tx, a, check); err != nil {
		return err
	}
	if err = use(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func firstPolicy(ctx context.Context, tx *sql.Tx, a api.AgentAttempt, check firstCheck) error {
	p, err := readCurrentAttemptPolicy(ctx, tx, a.Caller, a.Operation)
	if err != nil || p == nil {
		return errFirstState
	}
	p.AttemptId = a.AttemptId
	return check.Evaluate(ctx, *p)
}
