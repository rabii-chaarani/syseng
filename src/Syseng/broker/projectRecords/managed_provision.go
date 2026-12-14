//go:build darwin && arm64

package projectRecords

import (
	"context"
	"database/sql"
	"net/url"
	"os"

	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

type installation = first.InstallSpec

var errInstallation = first.ErrUnverified

// Use existing files only. A crash can leave empty placeholders, never a
// usable activation. A retry cannot truncate or repurpose any of them.
func ProvisionFirstUse(ctx context.Context, s first.InstallSpec) error {
	if err := managedFiles(s, true); err != nil {
		return err
	}
	for _, path := range []string{s.Control, s.Journal, s.Records} {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		if err = file.Close(); err != nil {
			return err
		}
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
	if err = attachFirstStores(ctx, conn, s); err != nil {
		return err
	}
	return installFirstRows(ctx, conn, s)
}

func managedURI(path string) string {
	return (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&_txlock=immediate&_pragma=busy_timeout(10000)&_pragma=synchronous(EXTRA)"}).String()
}
