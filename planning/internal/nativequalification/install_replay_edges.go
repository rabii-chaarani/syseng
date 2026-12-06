// Verify both sets of edges independently. The full verifier has one added
// receipt prerequisite; the receipt itself carries only the copied native
// assembly and deployment prerequisites.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// verifyEdges compares the exact stored edge positions for both task rows.
func verifyEdges(tx *sql.Tx, full, receipt taskRow, item plannedTarget) error {
	fullEdges, err := loadPrerequisites(tx, full.ID)
	if err != nil {
		return err
	}
	receiptEdges, err := loadPrerequisites(tx, receipt.ID)
	if err != nil {
		return err
	}
	if !samePrerequisites(fullEdges, item.ExpectedFullEdges) || !samePrerequisites(receiptEdges, item.CopiedPrerequisites) {
		return fmt.Errorf("native qualification conflict: prerequisite graph changed for %s", full.ID)
	}
	return nil
}
