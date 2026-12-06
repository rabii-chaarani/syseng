package nativequalification

import (
	"strings"
	"testing"
)

// TestCompletionRequiresReceiptAndMatchingBuilds checks that full platform
// evidence cannot pass until its direct, completed receipt has matching hashes.
func TestCompletionRequiresReceiptAndMatchingBuilds(t *testing.T) {
	db := openQualificationDB(t)
	good := evidenceJSON(testModelRevision, repeated("2"), repeated("3"))
	// Missing direct linkage is reported before any receipt can be trusted.
	tx := mustBegin(t, db)
	err := ValidateCompletion(tx, Targets[0].Full, good)
	requireErrorText(t, err, "receipt prerequisite")
	_ = tx.Rollback()

	// Use a fresh transaction because Install owns no commit.
	// Installation persists only the extra rows and graph edges.
	tx = mustBegin(t, db)
	if _, err := Install(tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// The stored receipt is the reference point for the following comparison.
	if _, err := db.Exec("UPDATE tasks SET state='completed',agent='reviewer',detail=? WHERE id=?", good, Targets[0].Receipt); err != nil {
		t.Fatal(err)
	}
	// Keep model and profile pins fixed to isolate the native-build mismatch.
	tx = mustBegin(t, db)
	mismatch := evidenceJSON(testModelRevision, repeated("4"), repeated("3"))
	// Only the build hash differs; model and profile identity remain pinned.
	if err := ValidateCompletion(tx, Targets[0].Full, mismatch); err == nil || !strings.Contains(err.Error(), "match") {
		t.Fatalf("mismatching build should be rejected, got %v", err)
	}
	if err := ValidateCompletion(tx, Targets[0].Full, good); err != nil {
		// This control proves the rejection was limited to mismatched build identity.
		t.Fatalf("matching evidence should pass: %v", err)
	}
	// The match depends on the direct prerequisite inserted during installation.
	// Both checks run against one snapshot before this read-only transaction closes.
	// The caller transaction holds no write lock for this validation path.
	_ = tx.Rollback()
}
