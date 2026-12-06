// The full verifier depends on its own platform's receipt task. Consult
// the relation as well as the task row, since a receipt kept for evidence
// could exist outside the current verification graph. Revalidate the
// stored proof before using its artifact identity for a match.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// readReceiptEvidence requires the full task's direct receipt edge and an
// approved completed receipt before comparing build and profile identities.
func readReceiptEvidence(tx *sql.Tx, target Target) (completionEvidence, error) {
	var count int
	if err := tx.QueryRow("SELECT count(*) FROM prerequisites WHERE task_id=? AND prerequisite_id=?", target.Full, target.Receipt).Scan(&count); err != nil {
		return completionEvidence{}, fmt.Errorf("read receipt prerequisite for %s: %w", target.Full, err)
	}
	if count != 1 {
		return completionEvidence{}, fmt.Errorf("receipt prerequisite is missing for %s", target.Full)
	}
	var state string
	var detail sql.NullString
	if err := tx.QueryRow("SELECT state,detail FROM tasks WHERE id=?", target.Receipt).Scan(&state, &detail); err != nil {
		return completionEvidence{}, fmt.Errorf("receipt prerequisite for %s is unavailable: %w", target.Full, err)
	}
	if state != "completed" || !detail.Valid {
		return completionEvidence{}, fmt.Errorf("receipt prerequisite for %s is not completed", target.Full)
	}
	return reviewedProof(tx, detail.String)
}
