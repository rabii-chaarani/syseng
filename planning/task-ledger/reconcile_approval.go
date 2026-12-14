package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

func approvedFiles(tx *sql.Tx, s snapshot, revisedRoot string, active bool) (map[string]string, error) {
	var pin string
	if err := tx.QueryRow("SELECT value FROM metadata WHERE name='model_revision'").Scan(&pin); err != nil {
		return nil, err
	}
	if active && revisedRoot == "" {
		var data string
		if err := tx.QueryRow("SELECT approved FROM plan_config WHERE id=1").Scan(&data); err != nil {
			return nil, err
		}
		var approved map[string]string
		if err := json.Unmarshal([]byte(data), &approved); err != nil {
			return nil, err
		}
		if approved["baseline"] != pin {
			return nil, fmt.Errorf("ledger approval changed; reconcile the approved baseline first")
		}
		return approved, nil
	}
	return approvalInventory(s, pin, revisedRoot)
}
