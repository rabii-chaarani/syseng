// Read the active model pin from the ledger before validating its proofs.
// A working checkout can legitimately be ahead of that recorded revision.
// Keep pin formatting checks shared by the planner and evidence validator.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// lowerSHA256 accepts only the evidence format used by the pinned model,
// native build, and effective-profile inventory revisions.
func lowerSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, character := range value {
		if !(character >= '0' && character <= '9') && !(character >= 'a' && character <= 'f') {
			return false
		}
	}
	return true
}

// metadataValue reads a required pin without creating or rewriting metadata.
func metadataValue(tx *sql.Tx, key string) (string, error) {
	var value string
	if err := tx.QueryRow("SELECT value FROM metadata WHERE name=?", key).Scan(&value); err == sql.ErrNoRows {
		return "", fmt.Errorf("native qualification conflict: missing pinned metadata %s", key)
	} else if err != nil {
		return "", fmt.Errorf("read metadata %s: %w", key, err)
	}
	return value, nil
}
