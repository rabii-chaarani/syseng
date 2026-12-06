package nativequalification

import (
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"
)

// checkReceiptModelReferences ensures a receipt traces to both platform and
// UC02 owners without reordering either source's model references.
func checkReceiptModelReferences(t *testing.T, tx *sql.Tx, full, receipt taskRow) {
	t.Helper()
	var actual, platform, useCase []string
	decodeList(t, receipt.ModelElements, &actual)
	decodeList(t, full.ModelElements, &platform)
	var raw string
	if err := tx.QueryRow("SELECT model_elements FROM tasks WHERE id='Planning.UC02.red'").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	decodeList(t, raw, &useCase)
	// Platform links come first, followed by links from the UC02 source task.
	// This asserts model ownership without altering either source row.
	if !reflect.DeepEqual(actual, unique(append(platform, useCase...))) {
		t.Fatalf("receipt model references changed: %v", actual)
	}
}

// checkReceiptCaseIDs keeps the case list in the approved, stable order.
func checkReceiptCaseIDs(t *testing.T, receipt taskRow) {
	t.Helper()
	// Deterministic case order keeps the serialized plan digest stable.
	// An empty list would lose the approved use-case coverage.
	var actual []string
	decodeList(t, receipt.VerificationCases, &actual)
	if !reflect.DeepEqual(actual, CaseIDs) {
		t.Fatalf("receipt case IDs changed: %v", actual)
	}
}

// equalJSONRecords compares raw descriptors semantically after JSON encoding.
func equalJSONRecords(left, right []json.RawMessage) bool {
	leftJSON, _ := json.Marshal(left)
	rightJSON, _ := json.Marshal(right)
	return reflect.DeepEqual(leftJSON, rightJSON)
}
