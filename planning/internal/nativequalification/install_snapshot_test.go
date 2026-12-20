package nativequalification

import (
	"database/sql"
	"testing"
)

// fullTaskSnapshot covers immutable definitions plus every lifecycle column
// Install could otherwise accidentally overwrite on existing platform rows.
type fullTaskSnapshot struct {
	// The row snapshot covers every field the amendment is allowed to observe.
	// Definition covers the stable fields used by the amendment digest.
	Definition taskDefinition
	// Lifecycle values prove the write path does not reset existing work.
	State     string
	Agent     sql.NullString
	UpdatedAt sql.NullString
	Detail    sql.NullString
}

// snapshotFullTasks captures source task definitions and mutable columns before insertion.
func snapshotFullTasks(t *testing.T, tx *sql.Tx) []fullTaskSnapshot {
	t.Helper()
	// Keep snapshots in the same order as the approved Targets slice.
	before := make([]fullTaskSnapshot, len(Targets))
	for index, target := range Targets {
		row, err := loadTask(tx, target.Full)
		if err != nil {
			t.Fatal(err)
		}
		// Snapshot both the stable definition and lifecycle values.
		// Both rows are checked so platform-specific fields cannot be skipped.
		before[index] = taskSnapshot(t, tx, target.Full, row)
	}
	return before
}

// assertFullTasksUnchanged compares the complete snapshot after the new rows exist.
func assertFullTasksUnchanged(t *testing.T, tx *sql.Tx, before []fullTaskSnapshot) {
	t.Helper()
	// Every original row must still match before the caller commits.
	for index, target := range Targets {
		row, err := loadTask(tx, target.Full)
		if err != nil {
			t.Fatal(err)
		}
		after := taskSnapshot(t, tx, target.Full, row)
		if after != before[index] {
			t.Fatalf("install changed existing task fields for %s", target.Full)
		}
	}
}

// taskSnapshot includes updated_at, state, owner, and evidence beside immutable fields.
func taskSnapshot(t *testing.T, tx *sql.Tx, id string, row taskRow) fullTaskSnapshot {
	t.Helper()
	// updated_at is not in taskDefinition but still must remain untouched.
	// Include completion detail to catch a silent evidence reset.
	var updatedAt sql.NullString
	if err := tx.QueryRow("SELECT updated_at FROM tasks WHERE id=?", id).Scan(&updatedAt); err != nil {
		t.Fatal(err)
	}
	return fullTaskSnapshot{
		Definition: row.definition(), State: row.State, Agent: row.Agent,
		UpdatedAt: updatedAt, Detail: row.Detail,
	}
}
