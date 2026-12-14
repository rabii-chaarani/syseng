package firstneeds

import (
	"context"
	"database/sql"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (c *Controller) checkSpend(ctx context.Context, tx *sql.Tx, q Request, key bc.UC01FirstNeedsEffectKey) error {
	var n int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM activation WHERE project=? AND manifest=? AND spent=? AND receipt=? AND revoked=0`, c.spec.Caller.ProjectId, Digest(c.spec.Bytes()), q.Reference, keyDigest(key)).Scan(&n)
	if err != nil || n != 1 {
		return ErrUnverified
	}
	raw, err := c.retained(ctx)
	if err != nil || Digest(raw) != keyDigest(key) {
		return ErrUnverified
	}
	return ctx.Err()
}
