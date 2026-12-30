//go:build darwin && arm64

package projectRecords

import (
	"context"
	"database/sql"
)

func checkManagedJournal(ctx context.Context, c *sql.Conn, name string) error {
	return managedJournal(ctx, c, name, !codebaseGraphBuild)
}

func managedJournal(ctx context.Context, c *sql.Conn, name string, initialize bool) error {
	var mode string
	var sync int
	pragma := "PRAGMA " + name + "."
	query := pragma + "journal_mode"
	if initialize {
		query += "=DELETE"
	}
	if err := c.QueryRowContext(ctx, query).Scan(&mode); err != nil || mode != "delete" {
		return errInstallation
	}
	if _, err := c.ExecContext(ctx, pragma+"synchronous=EXTRA"); err != nil {
		return err
	}
	if err := c.QueryRowContext(ctx, pragma+"synchronous").Scan(&sync); err != nil || sync != 3 {
		return errInstallation
	}
	return nil
}
