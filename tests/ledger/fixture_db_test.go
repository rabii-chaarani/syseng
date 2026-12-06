// Create a fresh ledger per scenario from the same initial dependency graph.
// The test program can modify the fixture to simulate an old claim or inject
// a SQLite failure. The CLI opens this path through its normal database
// driver and never sees the checkout's shared ledger.
// An independently retained original evidence string makes history loss
// observable during an amendment test.

package ledger_test

import (
	"database/sql"
	_ "embed"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

const modelPin = "1111111111111111111111111111111111111111111111111111111111111111"

//go:embed fixture.sql
var fixtureSQL string

type fixture struct {
	t      *testing.T
	binary string
	path   string
	db     *sql.DB
}

func newFixture(t *testing.T, binary string) *fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.sqlite3")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := &fixture{t: t, binary: binary, path: path, db: db}
	execFixture(f, fixtureSQL)
	execFixture(f, "INSERT INTO metadata VALUES('model_revision', ?),('plan_sha256', 'original-plan'),('base_plan_sha256', 'base-plan')", modelPin)
	return f
}

func execFixture(f *fixture, query string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(query, args...); err != nil {
		f.t.Fatal(err)
	}
}
