package main

import (
	"database/sql"
	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

func acceptanceFor(tx *sql.Tx, s snapshot, id string) (*acceptance.Brief, error) {
	t, err := taskDetail(tx, id)
	if err != nil || t.Phase == nil || (*t.Phase != "red" && *t.Phase != "green") {
		return nil, err
	}
	b := resolveTask(tx, s, t)
	if t.State == "completed" || b.Gap != "" {
		return &b, nil
	}
	if t.PairedTask == nil {
		return heldPair(b, "missing Red/Green pair"), nil
	}
	other, err := taskDetail(tx, *t.PairedTask)
	if err != nil {
		return nil, err
	}
	if other.State != "completed" && resolveTask(tx, s, other).ID != b.ID {
		return heldPair(b, "different acceptance criteria on the paired task"), nil
	}
	return &b, nil
}

func heldPair(b acceptance.Brief, reason string) *acceptance.Brief {
	return &acceptance.Brief{Scope: b.Scope, Model: b.Model, Gap: reason}
}
