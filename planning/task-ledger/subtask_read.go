package main

import (
	"database/sql"
)

// readTaskSubtaskForShow returns absent for preinstall ledgers and parents
// that have not received a group in an incrementally extended ledger.
func readTaskSubtaskForShow(tx *sql.Tx, id string) (string, bool, error) {
	exists, err := taskSubtasksTableExists(tx)
	if err != nil || !exists {
		return "", false, err
	}
	var definition string
	err = tx.QueryRow("SELECT definition FROM task_subtasks WHERE task_id = ?", id).Scan(&definition)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	return definition, err == nil, err
}
