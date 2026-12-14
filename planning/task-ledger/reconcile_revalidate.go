package main

import (
	"database/sql"
	"encoding/json"
)

// An active finding survives a release and subsequent scans. Only its own
// targeted evidence can close it. Archived task state is never rewritten.
func (p *graphPlan) revalidate(tx *sql.Tx, s snapshot) error {
	var previous string
	if err := tx.QueryRow("SELECT snapshot FROM plan_config WHERE id=1").Scan(&previous); err != nil {
		return err
	}
	var before snapshot
	if err := json.Unmarshal([]byte(previous), &before); err != nil {
		return err
	}
	if s.ManifestModel != s.Model || s.Approved["manifest"] != s.Files[".opensysml-go.json"] {
		for _, id := range []string{"Syseng.assemble.red", "Syseng.integrated-evidence"} {
			if _, ok := p.tasks[id]; ok {
				p.resolve(id, "model drift", "Reconcile approved model "+s.Model+" with generated manifest "+s.ManifestModel+" and prove the affected bindings.")
			}
		}
	}
	if err := p.keepFindings(tx); err != nil {
		return err
	}
	if before.Files != nil && hashValue(before.Files) != hashValue(s.Files) {
		p.changedOwners(before, s)
	}
	return p.reviewReceipts(tx, s)
}
