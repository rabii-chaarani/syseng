package main

import "database/sql"

type taskSubtasksEntry struct {
	TaskID     string `json:"task_id"`
	Definition string `json:"definition"`
}

// taskSubtasksTableExists keeps read paths compatible with ledgers created
// before the additive subtask table was installed.
func taskSubtasksTableExists(tx *sql.Tx) (bool, error) {
	var exists bool
	err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='task_subtasks')").Scan(&exists)
	return exists, err
}

// readTaskSubtasksEntries preserves the exact stored JSON text for hashing.
func readTaskSubtasksEntries(tx *sql.Tx) ([]taskSubtasksEntry, error) {
	return queryRows(tx, func(row scanner) (entry taskSubtasksEntry, err error) {
		err = row.Scan(&entry.TaskID, &entry.Definition)
		return entry, err
	}, "SELECT task_id,definition FROM task_subtasks ORDER BY task_id")
}
