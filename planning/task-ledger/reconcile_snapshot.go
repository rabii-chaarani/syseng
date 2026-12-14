package main

import (
	"database/sql"
	"fmt"
	"path/filepath"
)

func auditInput(tx *sql.Tx, r request, active bool) (snapshot, error) {
	root := r.root
	if active {
		if err := tx.QueryRow("SELECT root FROM plan_config WHERE id=1").Scan(&root); err != nil {
			return snapshot{}, err
		}
		if r.root != "" {
			input, err := filepath.Abs(r.root)
			if err != nil || input != root {
				return snapshot{}, fmt.Errorf("ledger bound to %s", root)
			}
		}
	}
	s, err := capture(root)
	if err != nil {
		return snapshot{}, err
	}
	s.Approved, err = approvedFiles(tx, s, r.approvedRoot, active)
	if err != nil {
		return snapshot{}, err
	}
	return s, nil
}
