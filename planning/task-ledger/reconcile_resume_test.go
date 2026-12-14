package main

import (
	"database/sql"
	"testing"
)

func TestSessionConverges(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	migrate(t, path, root)
	before := preview(t, path, root)
	if len(before.Added)+len(before.Edges)+len(before.Removed)+before.Missing != 0 {
		t.Fatalf("non-idempotent %+v", before)
	}
	mustManage(t, path, "session")
	if after := preview(t, path, root); after.Revision != before.Revision {
		t.Fatal("session wrote duplicate history")
	}
}

func TestMissingProofCannotCompleteOrResume(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	execLedgerFixture(t, path, "UPDATE tasks SET state='claimed',agent='owner' WHERE id='B.consumer'")
	result := migrate(t, path, root)
	requireOnlySuspendedTask(t, result, "B.consumer")
	mustReject(t, path, "A.implement", "complete", "B.consumer", "--agent", "owner", "--evidence", "any")
	mustReject(t, path, "", "resume", "B.consumer", "--agent", "owner")
	completeFixturePrerequisite(t, path)
	mustReject(t, path, "", "resume", "B.consumer", "--agent", "other")
	mustManage(t, path, "resume", "B.consumer", "--agent", "owner")
}

func completeFixturePrerequisite(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	// Simulate the separately verified prerequisite transition inside a transaction.
	tx, err := db.Begin()
	requireSubtaskSuccess(t, err)
	defer tx.Rollback()
	_, err = tx.Exec("UPDATE tasks SET state='completed',detail='historical evidence',agent='prior' WHERE id='A.implement'")
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, tx.Commit())
}

func requireOnlySuspendedTask(t *testing.T, report planReport, task string) {
	t.Helper()
	if len(report.Suspended) != 1 || report.Suspended[0] != task {
		t.Fatal(report.Suspended)
	}
}
