package main

import (
	"database/sql"
	"fmt"
)

func guardTransition(tx *sql.Tx, r request, s snapshot) error {
	switch r.command {
	case "resume", "claim", "complete":
	default:
		return nil
	}
	t, err := taskDetail(tx, r.task)
	if err != nil {
		return err
	}
	if r.command == "complete" && t.State == "completed" {
		return nil
	}
	var approval bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM plan_nodes WHERE id=? AND kind='approval')", t.ID).Scan(&approval); err != nil {
		return err
	}
	if approval {
		return fmt.Errorf("restore approved model inputs before proceeding")
	}
	if err = eligible(t.taskSummary); err != nil {
		return err
	}
	if r.command != "complete" {
		return canResume(r, t)
	}
	return recordProof(tx, r, t, s)
}
