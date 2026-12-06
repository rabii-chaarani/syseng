package nativequalification

import (
	"strings"
	"testing"
)

// TestCompletionRejectsUnknownAndDuplicateFields protects the review contract
// from JSON values whose evidence meaning is ambiguous or silently expanded.
func TestCompletionRejectsUnknownAndDuplicateFields(t *testing.T) {
	db := openQualificationDB(t)
	tx := mustBegin(t, db)
	good := evidenceJSON(testModelRevision, repeated("2"), repeated("3"))
	// Unrecognized fields cannot widen the receipt's reviewed meaning.
	unknown := strings.TrimSuffix(good, "}") + ",\"unexpected\":\"value\"}"
	requireErrorText(t, ValidateCompletion(tx, Targets[0].Receipt, unknown), "evidence")
	// Duplicate names must not let the consumer choose a different verdict.
	duplicate := strings.TrimSuffix(good, "}") + ",\"verdict\":\"pass\"}"
	requireErrorText(t, ValidateCompletion(tx, Targets[0].Receipt, duplicate), "evidence")
	badHash := strings.Replace(good, repeated("2"), strings.Repeat("A", 64), 1)
	requireErrorText(t, ValidateCompletion(tx, Targets[0].Receipt, badHash), "evidence")
	if err := ValidateCompletion(tx, "Other.task", "anything"); err != nil {
		t.Fatalf("unrelated task evidence should remain unrestricted: %v", err)
	}
	_ = tx.Rollback()
}
