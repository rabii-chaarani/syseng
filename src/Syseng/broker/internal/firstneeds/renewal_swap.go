package firstneeds

import (
	"context"
	"database/sql"
)

func (r Renewal) swap(ctx context.Context, tx *sql.Tx) error {
	result, err := tx.ExecContext(ctx, `UPDATE main.activation SET manifest=? WHERE project=? AND manifest=? AND revoked=0
 AND ((spent IS NULL AND receipt IS NULL AND ?='') OR (spent IS NOT NULL AND receipt=?))`,
		Digest(r.Next.Bytes()), r.Next.Caller.ProjectId, Digest(r.Prior.Bytes()), r.Receipt, r.Receipt)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return ErrUnverified
	}
	return ctx.Err()
}
