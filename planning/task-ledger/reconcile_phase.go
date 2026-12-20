package main

import (
	"database/sql"
	"fmt"
)

func evidencePhase(tx *sql.Tx, t taskView) (string, error) {
	if t.Phase == nil {
		return "", fmt.Errorf("unknown phase for %s", t.ID)
	}
	phase := *t.Phase
	var kind string
	err := tx.QueryRow("SELECT kind FROM plan_nodes WHERE id=?", t.ID).Scan(&kind)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}
	switch kind {
	case "resolution", "blocker", "revalidation":
		return "resolution", nil
	}
	return phase, nil
}

type proofHeader struct {
	Scope  struct{ ID string }
	Model  struct{ SHA256 string }
	Source struct {
		Revision string
		Tree     string `json:"tree_sha256"`
	}
	Draft struct {
		Base  string   `json:"approved_base"`
		Paths []string `json:"changed_paths"`
		Diff  struct{ SHA256 string }
	}
	Resolution struct {
		Target, Method string
		Evidence       struct{ Path, SHA256 string }
	}
}
