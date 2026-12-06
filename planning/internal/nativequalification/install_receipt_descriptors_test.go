package nativequalification

import (
	"database/sql"
	"encoding/json"
	"testing"
)

// checkReceiptDescriptors compares complete retained records with the pinned
// source so generator-only descriptor fields cannot disappear.
func checkReceiptDescriptors(t *testing.T, tx *sql.Tx, receipt taskRow) {
	t.Helper()
	var actual, source []json.RawMessage
	decodeList(t, receipt.VerificationTests, &actual)
	var raw string
	if err := tx.QueryRow("SELECT verification_tests FROM tasks WHERE id='Planning.UC02.red'").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	decodeList(t, raw, &source)
	// The helper selects the same IDs as generation while retaining whole records.
	// This catches loss of custom fields that an ID-only test would miss.
	expected, err := SelectCases(source)
	if err != nil {
		t.Fatal(err)
	}
	if !equalJSONRecords(actual, expected) {
		t.Fatal("receipt descriptors differ from selected pinned UC02 records")
	}
}
