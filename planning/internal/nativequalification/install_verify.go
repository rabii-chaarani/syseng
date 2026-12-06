// Verify an installed amendment by reading the two complete platform
// definitions under the same transaction as the marker and the database
// graph. Check the expected immutable fields first-hand, including
// verification descriptors, stable placement and the scope inherited from
// the pinned plan.
//
// Execution state is handled independently of the immutable definitions.
// A legitimate claim or completion leaves the same amendment installed.
// Evidence appropriate for the task and preservation of its native graph
// are checked before the command returns a successful no-op.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// verifyInstalled compares every immutable generated field and edge after a
// replay, while accepting task state that advanced through valid work.
func verifyInstalled(tx *sql.Tx, plan installPlan) error {
	for _, item := range plan.Targets {
		full, err := loadTask(tx, item.Target.Full)
		if err != nil {
			return err
		}
		receipt, err := loadTask(tx, item.Target.Receipt)
		if err != nil {
			return err
		}
		if err := verifyProgress(tx, full, receipt); err != nil {
			return err
		}
		if full.definition() != item.FullDefinition {
			return fmt.Errorf("native qualification conflict: immutable task fields changed for %s", full.ID)
		}
		if receipt.definition() != receiptDefinition(item.Receipt) {
			return fmt.Errorf("native qualification conflict: immutable task fields changed for %s", receipt.ID)
		}
		if err := verifyEdges(tx, full, receipt, item); err != nil {
			return err
		}
	}
	return nil
}

// receiptDefinition mirrors the inserted immutable columns and their SQL NULLs.
func receiptDefinition(task plannedTask) taskDefinition {
	return taskDefinition{
		ID: task.ID, Label: task.Label, WorkItem: task.WorkItem,
		Batch: task.Batch, BatchPosition: task.BatchPosition, SerialOrder: task.SerialOrder,
		Outcome: task.Outcome, ModelElements: task.ModelElements,
		VerificationCases: task.VerificationCases, VerificationTests: task.VerificationTests,
		Phase: sql.NullString{String: task.Phase, Valid: true},
	}
}
