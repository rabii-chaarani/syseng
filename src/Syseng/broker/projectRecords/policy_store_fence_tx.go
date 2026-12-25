package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func runCurrentPolicyFence(
	ctx context.Context,
	store *PolicyStore,
	attempt sysengcontracts.AgentAttempt,
	verify func(*sql.Tx) error,
	use func(context.Context, brokercontracts.StoredAttemptPolicy) error,
) (found bool, err error) {
	conn, err := store.db.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	tx, endTx, err := first.BeginReadFence(ctx, conn)
	if err != nil {
		return false, err
	}
	defer endTx()
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	if err := store.checkHead(ctx, tx, false); err != nil {
		return false, err
	}
	policy, err := readCurrentAttemptPolicy(ctx, tx, attempt.Caller, attempt.Operation)
	if err != nil || policy == nil {
		return false, err
	}
	if verify != nil {
		if err := verify(tx); err != nil {
			return false, err
		}
	}
	if err := commitCurrentPolicyUse(ctx, store, tx, attempt, policy, use); err != nil {
		return true, err
	}
	return true, nil
}
