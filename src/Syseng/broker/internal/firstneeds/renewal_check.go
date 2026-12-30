package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
)

// Check the installer and both previously enrolled keys while holding
// the same immediate controller transaction used at writer entry.
func (c *Controller) verifyRenewal(ctx context.Context, tx *sql.Tx, root ed25519.PublicKey, r Renewal) error {
	_, err := c.verifyRenewalMetadata(ctx, tx, root, r)
	return err
}

func (c *Controller) verifyRenewalMetadata(ctx context.Context, tx *sql.Tx, root ed25519.PublicKey, r Renewal) (*N1ActivationMetadata, error) {
	if err := c.inspect(ctx, tx); err != nil {
		return nil, err
	}
	var pins int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM main.observed WHERE id IN (?,?,?)",
		"installer:"+Digest(root), "role:"+Digest(c.spec.Roles[0].Public), "role:"+Digest(c.spec.Roles[1].Public)).Scan(&pins)
	if err != nil || pins != 3 {
		return nil, ErrUnverified
	}
	var receipt sql.NullString
	if err = tx.QueryRowContext(ctx, "SELECT receipt FROM activation WHERE project=?", c.spec.Caller.ProjectId).Scan(&receipt); err != nil {
		return nil, err
	}
	if (c.acquire != nil || n1Scoped(c.spec)) && (!receipt.Valid || receipt.String == "") {
		return nil, ErrUnverified
	}
	if receipt.String != r.Receipt {
		return nil, ErrUnverified
	}
	if !n1Scoped(c.spec) {
		return nil, nil
	}
	metadata, err := ReadN1ActivationMetadata(ctx, tx, c.spec.Caller.ProjectId, root)
	if err != nil || metadata.Receipt != r.Receipt || !bytes.Equal(metadata.Canonical, c.spec.Bytes()) || !bytes.Equal(metadata.Canonical, r.Prior.Bytes()) {
		return nil, ErrUnverified
	}
	return &metadata, nil
}
