// SQLite references are resolved in the amendment transaction. Check for
// a receipt-name collision before the first insert, even if the existing
// task has a different state or purpose. A matching name alone is not
// proof of an installed amendment.
//
// Read prerequisite positions alongside IDs. The stored positions define
// the exact input graph to copy and the expected graph on replay. Any scan
// failure rejects the verification instead of comparing partial inputs.
// The caller controls the same transaction for both platforms.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// loadTaskIfExists distinguishes a safe fresh install from a partial or
// conflicting task-name collision without changing task rows.
func loadTaskIfExists(tx *sql.Tx, id string) (bool, error) {
	var found string
	err := tx.QueryRow("SELECT id FROM tasks WHERE id=?", id).Scan(&found)
	if err == sql.ErrNoRows {
		return false, sql.ErrNoRows
	}
	if err != nil {
		return false, fmt.Errorf("check task %s: %w", id, err)
	}
	return true, nil
}

// loadPrerequisites returns ordered task IDs and positions for exact graph checks.
func loadPrerequisites(tx *sql.Tx, taskID string) ([]prerequisite, error) {
	rows, err := tx.Query("SELECT prerequisite_id,position FROM prerequisites WHERE task_id=? ORDER BY position", taskID)
	if err != nil {
		return nil, fmt.Errorf("read prerequisites for %s: %w", taskID, err)
	}
	defer rows.Close()
	var result []prerequisite
	for rows.Next() {
		var item prerequisite
		if err := rows.Scan(&item.ID, &item.Position); err != nil {
			return nil, fmt.Errorf("read prerequisite for %s: %w", taskID, err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read prerequisites for %s: %w", taskID, err)
	}
	return result, nil
}
