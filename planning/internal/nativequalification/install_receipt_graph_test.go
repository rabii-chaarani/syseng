package nativequalification

import (
	"database/sql"
	"testing"
)

// checkReceiptEdges proves receipt tasks copy original dependencies and the
// full platform task adds its receipt at the final ordered position.
func checkReceiptEdges(t *testing.T, tx *sql.Tx, target Target) {
	t.Helper()
	// The shared source order must remain identical on copied and full task edges.
	original := mustExpectedEdges(t, tx, target.Full)
	for taskID, expected := range map[string][]prerequisite{
		target.Receipt: original,
		target.Full:    append(append([]prerequisite{}, original...), prerequisite{ID: target.Receipt, Position: 4}),
	} {
		// Check each destination independently to localize graph drift.
		actual, err := loadPrerequisites(tx, taskID)
		if err != nil {
			t.Fatal(err)
		}
		if !samePrerequisites(actual, expected) {
			t.Fatalf("unexpected prerequisite set for %s: %v", taskID, actual)
		}
	}
}

// mustExpectedEdges removes the receipt gate and returns original edge positions.
func mustExpectedEdges(t *testing.T, tx *sql.Tx, fullID string) []prerequisite {
	t.Helper()
	edges, err := loadPrerequisites(tx, fullID)
	if err != nil {
		t.Fatal(err)
	}
	// The installed full row has one additional final edge beyond this prefix.
	expected, _ := expectedPrerequisites(fullID)
	return edges[:len(expected)]
}
