package nativequalification

import (
	"database/sql"
	"fmt"
)

// taskRow is the complete persisted task shape needed to prove that an
// amendment is being applied to the expected ledger records.
type taskRow struct {
	taskDefinition
	State  string
	Agent  sql.NullString
	Detail sql.NullString
}

// taskDefinition excludes state and completion fields so task progress does
// not change the deterministic amendment identity.
type taskDefinition struct {
	ID                 string
	Label              string
	WorkItem           string
	Batch              int64
	BatchPosition      int64
	SerialOrder        int64
	Outcome            string
	ModelElements      string
	VerificationCases  string
	VerificationTests  string
	Phase              sql.NullString
	ImplementationTask sql.NullString
	ExpectedBehavior   sql.NullString
}

type prerequisite struct {
	ID       string `json:"id"`
	Position int64  `json:"position"`
}

// loadTask reads every immutable field used by the amendment digest and the
// mutable state columns needed for initial eligibility and replay checks.
func loadTask(tx *sql.Tx, id string) (taskRow, error) {
	var row taskRow
	err := tx.QueryRow(`SELECT id,label,work_item,batch,batch_position,serial_order,outcome,
		model_elements,verification_cases,verification_tests,state,agent,detail,phase,
		implementation_task,expected_behavior FROM tasks WHERE id=?`, id).Scan(
		&row.ID, &row.Label, &row.WorkItem, &row.Batch, &row.BatchPosition,
		&row.SerialOrder, &row.Outcome, &row.ModelElements, &row.VerificationCases,
		&row.VerificationTests, &row.State, &row.Agent, &row.Detail, &row.Phase,
		&row.ImplementationTask, &row.ExpectedBehavior,
	)
	if err == sql.ErrNoRows {
		return taskRow{}, fmt.Errorf("native qualification conflict: missing task %s", id)
	}
	if err != nil {
		return taskRow{}, fmt.Errorf("read task %s: %w", id, err)
	}
	return row, nil
}

// definition omits lifecycle values that may legitimately change after install.
func (row taskRow) definition() taskDefinition {
	return row.taskDefinition
}
