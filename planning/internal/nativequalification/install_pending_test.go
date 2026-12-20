package nativequalification

import "testing"

// TestInstallRejectsClaimedFullTask confirms a target cannot gain receipt work
// after an owner claims it and that the failed transaction leaves no rows.
func TestInstallRejectsClaimedFullTask(t *testing.T) {
	db := openQualificationDB(t)
	if _, err := db.Exec("UPDATE tasks SET state='claimed',agent='owner' WHERE id=?", Targets[0].Full); err != nil {
		t.Fatal(err)
	}
	// Claimed work has already begun and cannot accept new prerequisites.
	tx := mustBegin(t, db)
	_, err := Install(tx)
	requireErrorText(t, err, "pending")
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	// Check after rollback to prove partial task inserts were not committed.
	check := mustBegin(t, db)
	if countRows(t, check, "SELECT count(*) FROM tasks WHERE id LIKE '%.UC02SaveReceipts.verify'") != 0 {
		t.Fatal("failed first install left a receipt task behind")
	}
	_ = check.Rollback()
}
