package main

import (
	"database/sql"
	"database/sql/driver"

	"os"

	"modernc.org/sqlite"
)

func init() {
	sqlite.MustRegisterScalarFunction("syseng_acceptance_v1", 0, func(*sqlite.FunctionContext, []driver.Value) (driver.Value, error) { return int64(1), nil })
}

func acceptanceInstalled(tx *sql.Tx) (bool, error) {
	var active bool
	err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='trigger' AND name='guard_acceptance')").Scan(&active)
	return active, err
}

func acceptanceMode(tx *sql.Tx) (bool, error) {
	active, err := acceptanceInstalled(tx)
	return active || os.Getenv("SYSENG_ACCEPTANCE") == "1", err
}

// Every managed command prepares the snapshot update, including read-only resume.
// SQLite resolves the trigger function before checking the UPDATE predicate.
func activateAcceptance(tx *sql.Tx) error {
	if active, err := acceptanceInstalled(tx); err != nil || active {
		return err
	}
	_, err := tx.Exec(freezeLegacy + `CREATE TRIGGER guard_acceptance BEFORE UPDATE ON plan_config
 BEGIN SELECT syseng_acceptance_v1(); END;
 CREATE TRIGGER IF NOT EXISTS guard_acceptance_tasks BEFORE UPDATE ON tasks
 BEGIN SELECT syseng_acceptance_v1(); END`)
	return err
}
