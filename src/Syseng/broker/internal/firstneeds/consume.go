package firstneeds

import (
	"context"
	"database/sql"
)

func (c *Controller) consume(ctx context.Context, q Request) error {
	tx, err := c.control.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	release, err := c.effect(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err = c.inspect(ctx, tx); err != nil {
		return err
	}
	if err = recordUse(ctx, tx, q); err != nil {
		return err
	}
	return tx.Commit()
}

func recordUse(ctx context.Context, tx *sql.Tx, q Request) error {
	if err := checkAdmission(ctx, tx, q); err != nil {
		return err
	}
	if q.Purpose == "preflight" || q.Purpose == "inspect" {
		if _, err := tx.ExecContext(ctx, "INSERT INTO observed VALUES(?)", "begin:"+admissionRef(q)); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO observed VALUES(?)", "request:"+q.Exchange.RequestId)
	return err
}
