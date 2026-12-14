package firstneeds

import (
	"context"
	"database/sql"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func keyDigest(k bc.UC01FirstNeedsEffectKey) string {
	data, _ := json.Marshal(k)
	return Digest(data)
}

func (c *Controller) spend(ctx context.Context, tx *sql.Tx, q Request, k bc.UC01FirstNeedsEffectKey) error {
	if k.EffectId != q.Reference || k.Exchange != q.Exchange || k.Caller != c.spec.Caller {
		return ErrUnverified
	}
	result, err := tx.ExecContext(ctx, `UPDATE activation SET spent=?,receipt=?
 WHERE project=? AND spent IS NULL AND receipt IS NULL AND revoked=0`, k.EffectId, keyDigest(k), k.Caller.ProjectId)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return ErrUnverified
	}
	return retainKey(ctx, tx, k)
}
