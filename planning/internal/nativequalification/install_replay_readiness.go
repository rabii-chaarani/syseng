// Check that a progressed receipt still has its completed native deployment
// prerequisites. The CLI enforces readiness when taking a claim, and this
// replay check detects a state placed in the database through an older or
// external writer. A pending receipt is expected to wait for its prerequisites.
package nativequalification

import (
	"database/sql"
	"fmt"
)

func verifyReceiptReadiness(tx *sql.Tx, receipt taskRow) error {
	if receipt.State == "pending" {
		return nil
	}
	var waiting bool
	query := `SELECT EXISTS (SELECT 1 FROM prerequisites p LEFT JOIN tasks t ON t.id=p.prerequisite_id
		WHERE p.task_id=? AND t.state IS NOT 'completed')`
	if err := tx.QueryRow(query, receipt.ID).Scan(&waiting); err != nil {
		return err
	}
	if waiting {
		return fmt.Errorf("native qualification conflict: %s progressed before its prerequisites completed", receipt.ID)
	}
	return nil
}
