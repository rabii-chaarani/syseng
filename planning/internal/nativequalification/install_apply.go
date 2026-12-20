// Write only the additive changes described by the checked plan. Each
// receipt row gets the same prerequisite positions as its full verifier
// had before the amendment, then its own link is appended to that
// verifier. Original task definitions and execution history stay available
// for review. The digest is recorded after both platform rows and edges
// exist in the transaction, so an insertion error cannot leave a marker
// for work SQLite rolled back.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// applyPlan inserts receipt tasks and edges plus one marker through the caller's
// transaction. It never updates any existing task field or metadata pin.
func applyPlan(tx *sql.Tx, plan installPlan, digest string) error {
	for _, item := range plan.Targets {
		if err := insertReceiptTask(tx, item.Receipt); err != nil {
			return err
		}
		if err := insertReceiptEdges(tx, item); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("INSERT INTO metadata(name,value) VALUES(?,?)", AmendmentKey, digest); err != nil {
		return fmt.Errorf("record native qualification amendment: %w", err)
	}
	return nil
}

// insertReceiptTask writes only the generated task fields; database defaults
// leave ownership and completion state pending and unassigned.
func insertReceiptTask(tx *sql.Tx, task plannedTask) error {
	_, err := tx.Exec(`INSERT INTO tasks(
		id,label,work_item,batch,batch_position,serial_order,outcome,model_elements,
		verification_cases,verification_tests,phase
	) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, task.ID, task.Label, task.WorkItem, task.Batch,
		task.BatchPosition, task.SerialOrder, task.Outcome, task.ModelElements,
		task.VerificationCases, task.VerificationTests, task.Phase)
	if err != nil {
		return fmt.Errorf("insert native receipt task %s: %w", task.ID, err)
	}
	return nil
}

// insertReceiptEdges copies the three original platform prerequisites, then
// makes the receipt a direct prerequisite of its full platform verifier.
func insertReceiptEdges(tx *sql.Tx, item plannedTarget) error {
	for _, edge := range item.CopiedPrerequisites {
		if _, err := tx.Exec("INSERT INTO prerequisites(task_id,prerequisite_id,position) VALUES(?,?,?)", item.Target.Receipt, edge.ID, edge.Position); err != nil {
			return fmt.Errorf("copy prerequisite %s to %s: %w", edge.ID, item.Target.Receipt, err)
		}
	}
	last := item.ExpectedFullEdges[len(item.ExpectedFullEdges)-1]
	if _, err := tx.Exec("INSERT INTO prerequisites(task_id,prerequisite_id,position) VALUES(?,?,?)", item.Target.Full, item.Target.Receipt, last.Position); err != nil {
		return fmt.Errorf("add receipt prerequisite to %s: %w", item.Target.Full, err)
	}
	return nil
}
