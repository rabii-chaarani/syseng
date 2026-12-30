//go:build darwin && arm64

package projectRecords

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"net/url"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

type installation = first.InstallSpec

var errInstallation = first.ErrUnverified

// Use existing files only. A crash can leave empty placeholders, never a
// usable activation. A retry cannot truncate or repurpose any of them.
func ProvisionFirstUse(ctx context.Context, s first.InstallSpec, installer ed25519.PublicKey) error {
	if len(installer) != ed25519.PublicKeySize {
		return errInstallation
	}
	if err := managedFiles(s, true); err != nil {
		return err
	}
	return createManagedStores(ctx, s, func() error { return managedFiles(s, false) }, func(c *sql.Conn) error {
		return installFirstRows(ctx, c, s, first.Digest(installer))
	})
}

func createManagedStores(ctx context.Context, s installation, verify func() error, install func(*sql.Conn) error) error {
	if err := createFirstStores(s); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", managedURI(s.Records))
	if err != nil {
		return err
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err = verify(); err != nil {
		return err
	}
	if err = attachFirstFiles(ctx, conn, s); err != nil {
		return err
	}
	return install(conn)
}

func managedURI(path string) string {
	return (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&_txlock=immediate&_pragma=busy_timeout(10000)&_pragma=synchronous(EXTRA)"}).String()
}
