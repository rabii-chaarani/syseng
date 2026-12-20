package main

import (
	"database/sql"

	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

func applyAcceptance(tx *sql.Tx, r request, s snapshot, p *planReport) (*acceptance.Brief, error) {
	switch r.command {
	case "audit", "session", "reconcile":
		if r.command == "reconcile" {
			if err := activateAcceptance(tx); err != nil {
				return nil, err
			}
		}
		return nil, auditAcceptance(tx, s, p)
	case "show", "claim", "resume", "complete":
		b, err := acceptanceFor(tx, s, r.task)
		if err != nil || r.command == "show" {
			return b, err
		}
		if r.command == "complete" {
			var done bool
			if err := tx.QueryRow("SELECT state='completed' FROM tasks WHERE id=?", r.task).Scan(&done); err != nil || done {
				return b, err
			}
		}
		err = checkAcceptance(b, r)
		if err != nil && b != nil && b.Gap == "" && equivalentCoverage(tx, b, r) {
			return b, nil
		}
		return b, err
	}
	return nil, nil
}
