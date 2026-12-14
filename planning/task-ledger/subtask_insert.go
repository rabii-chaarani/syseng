// Create the auxiliary table only after confirming the installed snapshot.
// Requiring the existing parent ID keeps each group attached to the claim.
package main

import "database/sql"

func insertTaskSubtaskGroups(tx *sql.Tx, added []taskSubtasksEntry) error {
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS task_subtasks(
		task_id TEXT PRIMARY KEY REFERENCES tasks(id),
		definition TEXT NOT NULL)`); err != nil {
		return err
	}
	for _, entry := range added {
		if _, err := tx.Exec("INSERT INTO task_subtasks(task_id,definition) VALUES(?,?)", entry.TaskID, entry.Definition); err != nil {
			return err
		}
	}
	return nil
}
