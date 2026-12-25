//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"database/sql"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func retainN1ActivationManifest(ctx context.Context, tx *sql.Tx, spec first.InstallSpec, root ed25519.PublicKey, signature []byte) error {
	metadata, err := first.NewN1ActivationMetadata(spec, root, signature)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE TABLE controller.n1_activation_manifest(
project TEXT PRIMARY KEY,spec BLOB NOT NULL,signature BLOB NOT NULL)`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "CREATE TABLE reservation.n1_latest(project TEXT PRIMARY KEY,manifest TEXT NOT NULL)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO reservation.n1_latest VALUES(?,?)", spec.Caller.ProjectId, metadata.Manifest); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO controller.n1_activation_manifest(project,spec,signature) VALUES(?,?,?)",
		spec.Caller.ProjectId, metadata.Canonical, metadata.Signature)
	return err
}
