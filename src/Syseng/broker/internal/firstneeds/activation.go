package firstneeds

import (
	"context"
	"database/sql"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (c *Controller) inspect(ctx context.Context, db queryer) error {
	var spent, receipt sql.NullString
	query := "SELECT spent,receipt FROM activation WHERE project=? AND manifest=? AND revoked=0"
	if n1Scoped(c.spec) {
		query += " AND EXISTS (SELECT 1 FROM reservation.n1_latest j WHERE j.project=activation.project AND j.manifest=activation.manifest)"
	}
	err := db.QueryRowContext(ctx, query, c.spec.Caller.ProjectId, Digest(c.spec.Bytes())).Scan(&spent, &receipt)
	if err != nil {
		return ErrUnverified
	}
	blob, err := c.retained(ctx)
	if err != nil {
		return err
	}
	if !spent.Valid {
		if receipt.Valid || blob != nil {
			return ErrUnverified
		}
		return nil
	}
	if !receipt.Valid || Digest(blob) != receipt.String {
		return ErrUnverified
	}
	var key bc.UC01FirstNeedsEffectKey
	if json.Unmarshal(blob, &key) != nil || key.EffectId != spent.String {
		return ErrUnverified
	}
	return nil
}
