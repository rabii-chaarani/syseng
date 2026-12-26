//go:build syseng_codebasegraph && cgo

package projectRecords

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestN1StrictJournalReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "state.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	var mode string
	if err = db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("setup: %v %s", err, mode)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openProtectedFile(ctx, path)
	if err == nil {
		reopened.Close()
		t.Error("reopen silently changed journal mode")
	}
	check, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	if err = check.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("retained mode changed: %v %s", err, mode)
	}
}

func TestN1InterruptedReopen(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if db, err := openProtectedFile(ctx, filepath.Join(t.TempDir(), "missing")); err == nil {
		db.Close()
		t.Fatal("canceled open accepted")
	}
}
