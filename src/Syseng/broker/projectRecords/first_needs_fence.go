package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var errFirstState = errors.New("first Needs eligibility is unestablished")

// Use the live policy pool's immediate transaction; nesting WithCurrentPolicy
// would deadlock the single connection and split the compare from the write.
func (s *PolicyStore) firstFence(ctx context.Context, a api.AgentAttempt, check firstCheck, use func(*sql.Tx) error) error {
	_, err := s.firstFenceDraft(ctx, a, check, func(write *draftWriteTracker) error {
		return use(write.tx)
	}, nil)
	return err
}

func (s *PolicyStore) firstFenceDraft(ctx context.Context, a api.AgentAttempt, check firstCheck, use func(*draftWriteTracker) error, finish func(*draftWriteTracker) error) (bc.UC01DraftWriteDisposition, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || !s.live || !s.authorizedAttempt(a) {
		return bc.UC01DraftWriteDispositionNoAttempt, errFirstState
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return bc.UC01DraftWriteDispositionNoAttempt, err
	}
	defer tx.Rollback()
	if err := s.checkHead(ctx, tx, false); err != nil {
		return bc.UC01DraftWriteDispositionNoAttempt, err
	}
	if err := firstPolicy(ctx, tx, a, check); err != nil {
		return bc.UC01DraftWriteDispositionNoAttempt, err
	}
	write := &draftWriteTracker{tx: tx}
	err = use(write)
	if err == nil {
		err = s.checkHead(ctx, tx, true)
	}
	if err != nil {
		rollbackErr := tx.Rollback()
		if !write.attempted {
			return bc.UC01DraftWriteDispositionNoAttempt, err
		}
		if rollbackErr != nil {
			return bc.UC01DraftWriteDispositionUnknown, errors.Join(err, rollbackErr)
		}
		return bc.UC01DraftWriteDispositionFailed, err
	}
	if finish == nil {
		finish = func(write *draftWriteTracker) error { return write.tx.Commit() }
	}
	if err := finish(write); err != nil {
		if write.attempted {
			return bc.UC01DraftWriteDispositionUnknown, err
		}
		return bc.UC01DraftWriteDispositionNoAttempt, err
	}
	if write.attempted {
		return bc.UC01DraftWriteDispositionCommitted, nil
	}
	return bc.UC01DraftWriteDispositionNoAttempt, nil
}

func firstPolicy(ctx context.Context, tx *sql.Tx, a api.AgentAttempt, check firstCheck) error {
	p, err := readCurrentAttemptPolicy(ctx, tx, a.Caller, a.Operation)
	if err != nil || p == nil {
		return errFirstState
	}
	p.AttemptId = a.AttemptId
	return check.Evaluate(ctx, *p)
}
