//go:build darwin && arm64

package projectRecords

import (
	"context"
	"database/sql"
)

// Main and both attached stores must use rollback journals on disk.
// In particular a WAL database cannot join this multi-file commit.
func attachFirstStores(ctx context.Context, c *sql.Conn, s installation) error {
	if err := managedFiles(s, false); err != nil {
		return err
	}
	return attachFirstFiles(ctx, c, s)
}

func attachFirstFiles(ctx context.Context, c *sql.Conn, s installation) error {
	for name, path := range map[string]string{"reservation": s.Journal, "controller": s.Control} {
		if _, err := c.ExecContext(ctx, "ATTACH DATABASE ? AS "+name, managedURI(path)); err != nil {
			return err
		}
	}
	for _, name := range []string{"main", "reservation", "controller"} {
		if err := managedJournal(ctx, c, name, true); err != nil {
			return err
		}
	}
	return nil
}

// The protected spend and full-key journal record share one durable
// transaction. A replacement connection without this attachment fails closed.
func attachJournal(ctx context.Context, db *sql.DB, path string) error {
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if _, err = c.ExecContext(ctx, "ATTACH DATABASE ? AS reservation", managedURI(path)); err != nil {
		return err
	}
	return checkManagedJournal(ctx, c, "reservation")
}
