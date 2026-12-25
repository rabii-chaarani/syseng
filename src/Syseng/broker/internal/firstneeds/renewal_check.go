package firstneeds

import (
	"context"
	"crypto/ed25519"
	"database/sql"
)

// Check the installer and both previously enrolled keys while holding
// the same immediate controller transaction used at writer entry.
func (c *Controller) verifyRenewal(ctx context.Context, tx *sql.Tx, root ed25519.PublicKey, r Renewal) error {
	if err := c.inspect(ctx, tx); err != nil {
		return err
	}
	var pins int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM main.observed WHERE id IN (?,?,?)",
		"installer:"+Digest(root), "role:"+Digest(c.spec.Roles[0].Public), "role:"+Digest(c.spec.Roles[1].Public)).Scan(&pins)
	if err != nil || pins != 3 {
		return ErrUnverified
	}
	var receipt sql.NullString
	if err = tx.QueryRowContext(ctx, "SELECT receipt FROM activation WHERE project=?", c.spec.Caller.ProjectId).Scan(&receipt); err != nil {
		return err
	}
	if (c.acquire != nil || n1Scoped(c.spec)) && (!receipt.Valid || receipt.String == "") {
		return ErrUnverified
	}
	if receipt.String != r.Receipt {
		return ErrUnverified
	}
	return nil
}
