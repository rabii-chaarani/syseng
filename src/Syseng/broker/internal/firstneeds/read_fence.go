package firstneeds

import (
	"context"
	"database/sql"
	"errors"
)

// BeginReadFence permits cancellation during acquisition. Once acquired, the
// caller must roll back or commit before releasing the transaction context.
func BeginReadFence(ctx context.Context, conn interface {
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
}) (*sql.Tx, context.CancelFunc, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	txCtx, endTx := context.WithCancel(context.WithoutCancel(ctx))
	stopAcquire := context.AfterFunc(ctx, endTx)
	tx, err := conn.BeginTx(txCtx, nil)
	stopped := stopAcquire()
	if err != nil {
		endTx()
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, nil, err
	}
	if !stopped || ctx.Err() != nil {
		rollbackErr := tx.Rollback()
		endTx()
		if ctxErr := ctx.Err(); ctxErr != nil {
			if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
				return nil, nil, errors.Join(ctxErr, rollbackErr)
			}
			return nil, nil, ctxErr
		}
		return nil, nil, errors.Join(errors.New("policy fence acquisition was canceled"), rollbackErr)
	}
	return tx, endTx, nil
}
