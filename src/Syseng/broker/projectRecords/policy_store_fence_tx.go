package projectRecords

import (
	"context"
	"database/sql"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func runCurrentPolicyFence(
	ctx context.Context,
	db *sql.DB,
	attempt sysengcontracts.AgentAttempt,
	use func(context.Context, brokercontracts.StoredAttemptPolicy) error,
) (found bool, err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	tx, endTx, err := beginPolicyFenceTransaction(ctx, conn)
	if err != nil {
		return false, err
	}
	defer endTx()
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	policy, err := readCurrentAttemptPolicy(ctx, tx, attempt.Caller, attempt.Operation)
	if err != nil || policy == nil {
		return false, err
	}
	if err := commitCurrentPolicyUse(ctx, tx, attempt.AttemptId, policy, use); err != nil {
		return true, err
	}
	return true, nil
}
