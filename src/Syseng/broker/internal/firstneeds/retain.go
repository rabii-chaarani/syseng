package firstneeds

import (
	"context"
	"database/sql"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func retainKey(ctx context.Context, tx *sql.Tx, k bc.UC01FirstNeedsEffectKey) error {
	data, err := json.Marshal(k)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE reservation.first_needs SET retained=?
 WHERE project=? AND proof=? AND generation=? AND retained IS NULL`, data, k.Caller.ProjectId, k.ProofId, k.ProofRevision)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return ErrUnverified
	}
	return tx.Commit()
}
