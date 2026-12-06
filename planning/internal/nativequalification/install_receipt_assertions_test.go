package nativequalification

import (
	"database/sql"
	"encoding/json"
	"testing"
)

// checkReceiptRows groups independent trace and graph assertions for one target.
func checkReceiptRows(t *testing.T, tx *sql.Tx, target Target) {
	t.Helper()
	// The task definitions are read from the same transaction Install changed.
	full, err := loadTask(tx, target.Full)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := loadTask(tx, target.Receipt)
	if err != nil {
		t.Fatal(err)
	}
	// Keep trace and graph assertions separate so a failure names its boundary.
	checkReceiptModelReferences(t, tx, full, receipt)
	checkReceiptCaseIDs(t, receipt)
	checkReceiptDescriptors(t, tx, receipt)
	checkReceiptEdges(t, tx, target)
}

// decodeList parses a persisted JSON field into the requested test shape.
func decodeList[T any](t *testing.T, raw string, output *T) {
	t.Helper()
	// A decoding error means the stored row no longer matches its generated schema.
	if err := json.Unmarshal([]byte(raw), output); err != nil {
		t.Fatal(err)
	}
}
