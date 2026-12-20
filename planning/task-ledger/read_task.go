// Scan task details using the same summary columns as list and ready.
// The model references and case IDs are JSON arrays in SQLite. Decode
// those fields in the detailed view and keep the existing verification
// scaffold text field for callers that use its stored representation.
//
// Prerequisite reads use the recorded position to preserve useful blocker
// order. A left join keeps a corrupt missing reference visible during a
// claim, so it cannot disappear from the waiting list. The full schedule
// diagnoses the same reference as invalid when it reads the graph.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

func readTask(tx *sql.Tx, id string) (task taskView, err error) {
	var model, cases string
	query := "SELECT " + summaryColumns + `,outcome,model_elements,verification_cases,
		implementation_task,expected_behavior,verification_tests FROM tasks WHERE id = ?`
	columns := append(summaryDestinations(&task.taskSummary), &task.Outcome, &model, &cases,
		&task.ImplementationTask, &task.ExpectedBehavior, &task.VerificationTests)
	if err = tx.QueryRow(query, id).Scan(columns...); err == sql.ErrNoRows {
		return task, fmt.Errorf("Unknown task %q. Use list to see valid IDs", id)
	}
	if err != nil {
		return task, err
	}
	if err = json.Unmarshal([]byte(model), &task.ModelElements); err != nil {
		return task, fmt.Errorf("task %s model elements: %w", id, err)
	}
	err = json.Unmarshal([]byte(cases), &task.VerificationCases)
	projectRecordedDetail(&task.taskSummary)
	return task, err
}

type prerequisite struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

func taskPrerequisites(tx *sql.Tx, id string) ([]prerequisite, error) {
	return queryRows(tx, func(row scanner) (item prerequisite, err error) {
		err = row.Scan(&item.ID, &item.State)
		return item, err
	}, `SELECT p.prerequisite_id,coalesce(t.state, 'missing') FROM prerequisites p LEFT JOIN tasks t ON t.id=p.prerequisite_id
		WHERE p.task_id=? ORDER BY p.position`, id)
}
