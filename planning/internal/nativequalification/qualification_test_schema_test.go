package nativequalification

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

const testModelRevision = "1111111111111111111111111111111111111111111111111111111111111111"

// openQualificationDB builds an isolated SQLite ledger with the production
// task-state and prerequisite constraints needed by the native adapter.
func openQualificationDB(t *testing.T) *sql.DB {
	t.Helper()
	// Each test receives a disposable database instead of the shared task ledger.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	// One connection keeps the in-memory schema shared with every transaction.
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	createQualificationSchema(t, db)
	// Foreign-key enforcement makes invalid copied edges fail in the fixture too.
	// The command applies to the single connection reserved above.
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		t.Fatal(err)
	}
	seedQualificationRows(t, db)
	return db
}

// createQualificationSchema models only the existing tables the adapter uses.
func createQualificationSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	// Keep lifecycle and edge constraints aligned with the production ledger.
	statements := []string{
		"CREATE TABLE metadata(name TEXT PRIMARY KEY,value TEXT NOT NULL)",
		"CREATE TABLE tasks(" +
			"id TEXT PRIMARY KEY,label TEXT NOT NULL,work_item TEXT NOT NULL,batch INTEGER NOT NULL," +
			"batch_position INTEGER NOT NULL,serial_order INTEGER NOT NULL UNIQUE,outcome TEXT NOT NULL," +
			"model_elements TEXT NOT NULL,verification_cases TEXT NOT NULL,verification_tests TEXT NOT NULL," +
			"state TEXT NOT NULL DEFAULT 'pending',agent TEXT,updated_at TEXT,detail TEXT,phase TEXT," +
			"implementation_task TEXT,expected_behavior TEXT,UNIQUE(batch,batch_position)," +
			"CHECK((state='pending' AND agent IS NULL AND detail IS NULL) OR " +
			"(state='claimed' AND agent IS NOT NULL AND detail IS NULL) OR " +
			"(state IN ('blocked','completed') AND agent IS NOT NULL AND detail IS NOT NULL)))",
		"CREATE TABLE prerequisites(" +
			"task_id TEXT NOT NULL REFERENCES tasks(id),prerequisite_id TEXT NOT NULL REFERENCES tasks(id)," +
			"position INTEGER NOT NULL,PRIMARY KEY(task_id,prerequisite_id),UNIQUE(task_id,position)," +
			"CHECK(task_id<>prerequisite_id))",
	}
	// Keep the lifecycle checks and graph uniqueness rules used by production.
	// The adapter reads these base tables and does not need a test projection.
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
}
