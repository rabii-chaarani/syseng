//go:build darwin && arm64

package projectRecords

import (
	"context"
	"database/sql"
)

// OpenFirstStores never bootstraps a missing database or resets a spent
// proof. The controller must be protected independently of both stores.
func OpenFirstStores(ctx context.Context, s installation) (*sql.DB, *sql.DB, error) {
	if err := managedFiles(s, false); err != nil {
		return nil, nil, err
	}
	return openFirstFiles(ctx, s)
}

func openFirstFiles(ctx context.Context, s installation) (*sql.DB, *sql.DB, error) {
	controller, err := openProtectedFile(ctx, s.Control)
	if err != nil {
		return nil, nil, err
	}
	journal, err := openProtectedFile(ctx, s.Journal)
	if err != nil {
		controller.Close()
		return nil, nil, err
	}
	if err = attachJournal(ctx, controller, s.Journal); err != nil {
		controller.Close()
		journal.Close()
		return nil, nil, err
	}
	return controller, journal, nil
}

func openProtectedFile(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", managedURI(path))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}
	err = checkManagedJournal(ctx, conn, "main")
	conn.Close()
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
