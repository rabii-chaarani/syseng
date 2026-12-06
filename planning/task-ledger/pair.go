// Red rows store their Green ID as part of the plan. Follow that same
// link in reverse for a Green rather than deriving IDs from suffixes.
// Some historical implementation tasks have no paired Red in their
// recorded row, so their display uses null for the partner.
package main

import "database/sql"

func pairedTask(tx *sql.Tx, task taskView) (*string, error) {
	if task.ImplementationTask != nil {
		return task.ImplementationTask, nil
	}
	var partner string
	err := tx.QueryRow("SELECT id FROM tasks WHERE phase = 'red' AND implementation_task = ?", task.ID).Scan(&partner)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &partner, err
}
