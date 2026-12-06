package nativequalification

import "testing"

// TestReplayRejectsReceiptProgressBeforeInputsComplete guards against manual
// state changes that bypass the ledger's ready-task prerequisite evaluation.
func TestReplayRejectsReceiptProgressBeforeInputsComplete(t *testing.T) {
	db := openQualificationDB(t)
	tx := mustBegin(t, db)
	if _, err := Install(tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// The assembly row remains pending and makes a copied prerequisite unavailable.
	proof := evidenceJSON(testModelRevision, repeated("2"), repeated("3"))
	if _, err := db.Exec("UPDATE tasks SET state='completed',agent='reviewer',detail=? WHERE id=?", proof, Targets[0].Receipt); err != nil {
		t.Fatal(err)
	}

	// A completed receipt with a pending copied dependency is invalid progress.
	// Replay must reject progress the ready-task view could not have allowed.
	tx = mustBegin(t, db)
	_, err := Install(tx)
	requireErrorText(t, err, "prerequisite")
	_ = tx.Rollback()
}
