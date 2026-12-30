package firstneeds

import (
	"bytes"
	"context"
	"database/sql"
)

func updateOne(ctx context.Context, tx *sql.Tx, statement string, args ...any) error {
	result, err := tx.ExecContext(ctx, statement, args...)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return ErrUnverified
	}
	return ctx.Err()
}

func (r Renewal) swap(ctx context.Context, tx *sql.Tx, metadata *N1ActivationMetadata) error {
	next, project := Digest(r.Next.Bytes()), r.Next.Caller.ProjectId
	if metadata == nil {
		return updateOne(ctx, tx, `UPDATE main.activation SET manifest=? WHERE project=? AND manifest=? AND revoked=0
 AND ((spent IS NULL AND receipt IS NULL AND ?='') OR (spent IS NOT NULL AND receipt=?))`, next, project, Digest(r.Prior.Bytes()), r.Receipt, r.Receipt)
	}
	if !bytes.Equal(metadata.Canonical, r.Prior.Bytes()) || metadata.Spent == "" || metadata.Receipt != r.Receipt {
		return ErrUnverified
	}
	if err := updateOne(ctx, tx, `UPDATE main.activation SET manifest=? WHERE project=? AND manifest=? AND spent=? AND receipt=? AND revoked=0`, next, project, metadata.Manifest, metadata.Spent, metadata.Receipt); err != nil {
		return err
	}
	if err := updateOne(ctx, tx, `UPDATE main.n1_activation_manifest SET spec=?,signature=? WHERE project=? AND spec=? AND signature=?`, r.Next.Bytes(), r.Signature, project, metadata.Canonical, metadata.Signature); err != nil {
		return err
	}
	// Advance the independent reservation witness in the same multi-file commit.
	return updateOne(ctx, tx, "UPDATE reservation.n1_latest SET manifest=? WHERE project=? AND manifest=?", next, project, metadata.Manifest)
}
