package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
)

// Read all persisted plan inputs at one transaction revision, including claims.
func ledgerRevision(tx *sql.Tx, s snapshot) (string, error) {
	h := sha256.New()
	enc := json.NewEncoder(h)
	if err := enc.Encode(s); err != nil {
		return "", err
	}
	for _, table := range []string{"tasks", "prerequisites", "metadata", "task_subtasks", "plan_nodes", "plan_edges", "plan_history", "plan_receipts", "plan_config"} {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n); err != nil {
			return "", err
		}
		if n == 0 {
			continue
		}
		if err := hashRows(tx, table, enc); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
