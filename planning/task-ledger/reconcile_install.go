package main

import (
	"database/sql"
	"encoding/json"
)

func initialPlan(tx *sql.Tx, s snapshot, active bool, r request) (int, error) {
	if active {
		if r.approvedRoot == "" {
			return 0, nil
		}
		data, err := json.Marshal(s.Approved)
		if err != nil {
			return 0, err
		}
		_, err = tx.Exec("UPDATE plan_config SET approved=? WHERE id=1 AND approved<>?", string(data), string(data))
		return 0, err
	}
	result, err := applyTaskSubtasks(tx)
	if err != nil {
		return 0, err
	}
	return result.AddedParents, installPlan(tx, s.Root, s.Approved)
}
