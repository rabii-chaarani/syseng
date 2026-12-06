package nativequalification

import "testing"

// TestInstallReplayKeepsValidProgress confirms the digest and graph are stable
// after both receipt and full tasks complete with matching reviewed evidence.
func TestInstallReplayKeepsValidProgress(t *testing.T) {
	// The test advances persisted rows through SQL to exercise replay against real state.
	db := openQualificationDB(t)
	tx := mustBegin(t, db)
	first, err := Install(tx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// The initial amendment transaction must commit before progress is simulated.
	// Mark copied prerequisites complete to model a receipt reachable through ready.
	// Direct SQL changes only lifecycle columns and leaves every digested field fixed.
	proof := evidenceJSON(testModelRevision, repeated("2"), repeated("3"))
	for _, id := range []string{
		"Syseng.assemble",
		"MacOSAppleSilicon.ipc", "MacOSAppleSilicon.worker",
		"WindowsX64.ipc", "WindowsX64.worker",
	} {
		// A receipt cannot become ready until every copied input is complete.
		if _, err := db.Exec("UPDATE tasks SET state='completed',agent='builder',detail='checked' WHERE id=?", id); err != nil {
			t.Fatal(err)
		}
	}
	// Both platform proofs use one model, build, and profile inventory.
	// Equal model, build, and profile values isolate replay from evidence drift.
	// The stored receipts use the same report and review references as well.
	for _, target := range Targets {
		// Record the receipt before its dependent full verification.
		for _, id := range []string{target.Receipt, target.Full} {
			if _, err := db.Exec("UPDATE tasks SET state='completed',agent='reviewer',detail=? WHERE id=?", proof, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The marker and row definitions must survive task state changes unchanged.
	// Persisted receipt positions remain part of the same deterministic digest.
	// One transaction validates both native rows against one metadata snapshot.
	// Matching replay exits before any insert is attempted.
	tx = mustBegin(t, db)
	replayed, err := Install(tx)
	if err != nil {
		t.Fatal(err)
	}
	if replayed.Installed || replayed.TasksAdded != 0 || replayed.PrerequisitesAdded != 0 || replayed.AmendmentSHA256 != first.AmendmentSHA256 {
		t.Fatalf("replay changed the amendment: first=%+v replay=%+v", first, replayed)
	}
	// Reapplying provenance must not duplicate task rows or graph edges.
	// Zero addition counts are required for a safe retry after task progress.
	// A replay never rewrites evidence, positions, tasks, or prerequisite edges.
	// The original source tasks are still the digest baseline.
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
