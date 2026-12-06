// Use the same SQLite fixture as the ledger command tests. Add plan pins
// so the amendment records the scope of this isolated ledger snapshot.
package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func subtaskFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.sqlite3")
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	_, err = db.Exec(subtaskFixtureSQL(t))
	requireSubtaskSuccess(t, err)
	return path
}
