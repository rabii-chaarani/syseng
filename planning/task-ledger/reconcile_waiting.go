package main

import (
	"database/sql"
)

func annotate(tx *sql.Tx, t *taskSummary) error {
	enabled, err := installed(tx)
	if err != nil || !enabled {
		return err
	}
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM plan_nodes WHERE id=? AND active=0)", t.ID).Scan(&t.Superseded)
	if err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT p.prerequisite_id FROM prerequisites p JOIN plan_pending u ON u.id=p.prerequisite_id WHERE p.task_id=? ORDER BY p.position`, t.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var dep string
		if err := rows.Scan(&dep); err != nil {
			return err
		}
		t.Waiting = append(t.Waiting, dep)
	}
	t.Suspended = t.State == "claimed" && (t.Superseded || len(t.Waiting) > 0)
	return rows.Err()
}
