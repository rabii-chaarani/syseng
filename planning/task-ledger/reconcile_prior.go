package main

import (
	"database/sql"
	"fmt"
)

func redProof(tx *sql.Tx, t taskView, phase, redReplay string) (string, error) {
	var prior string
	if redReplay != "" && phase != "green" {
		return "", fmt.Errorf("only Green can supply a historical Red receipt")
	}
	if phase == "green" {
		if t.PairedTask == nil {
			return "", fmt.Errorf("missing paired Red for %s", t.ID)
		}
		if err := tx.QueryRow("SELECT coalesce(detail,'') FROM tasks WHERE id=? AND state='completed'", *t.PairedTask).Scan(&prior); err != nil {
			return "", err
		}
	}
	if redReplay == "" {
		return prior, nil
	}
	return redReplay, verifyReplay(prior, redReplay)
}
