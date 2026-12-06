package nativequalification

import "testing"

// TestInstallAddsReceiptRowsWithoutTouchingPlatformTasks proves a first
// install adds two receipts and eight edges while preserving every source row.
func TestInstallAddsReceiptRowsWithoutTouchingPlatformTasks(t *testing.T) {
	db := openQualificationDB(t)
	tx := mustBegin(t, db)
	// Capture the originals before insertion so no-op source preservation is testable.
	before := snapshotFullTasks(t, tx)
	oldTasks := countRows(t, tx, "SELECT count(*) FROM tasks")
	oldEdges := countRows(t, tx, "SELECT count(*) FROM prerequisites")
	// Install returns before commit, leaving acceptance checks in this transaction.
	result, err := Install(tx)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Installed || result.TasksAdded != 2 || result.PrerequisitesAdded != 8 || !lowerSHA256(result.AmendmentSHA256) {
		t.Fatalf("unexpected install summary: %+v", result)
	}
	// Six copied inputs plus two full-task gates account for all new edges.
	if countRows(t, tx, "SELECT count(*) FROM tasks") != oldTasks+2 || countRows(t, tx, "SELECT count(*) FROM prerequisites") != oldEdges+8 {
		t.Fatal("install did not add exactly two tasks and eight prerequisite edges")
	}
	assertFullTasksUnchanged(t, tx, before)
	// Both targets receive their own links and full UC02 descriptors.
	// The original platform outcome strings are part of the row snapshot.
	for _, target := range Targets {
		checkReceiptRows(t, tx, target)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// A completed assertion path is the only path that reaches commit.
}
