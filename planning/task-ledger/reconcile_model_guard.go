package main

import (
	"database/sql"
)

func (p *graphPlan) checkApprovedScope(tx *sql.Tx, s snapshot) error {
	current := manifestMatches(s)
	if current && s.Model == s.ManifestModel {
		return nil
	}
	changed, broad := changedCases(s)
	broad = broad || !current || len(s.Approved) <= 3
	// Require the trusted snapshot for affected product work. Only the ledger
	// amendment can restore this guard, never a self-asserted evidence payload.
	const root = "Syseng.integrated-evidence"
	if _, ok := p.tasks[root]; !ok {
		return nil
	}
	guard := p.resolve(root, "model approval", "Restore matching approved model and generated bindings before product execution. Recorded model "+s.Approved["revision"]+", observed "+s.Model+".")
	n := p.nodes[guard]
	n.Kind = "approval"
	p.nodes[guard] = n
	return p.guardProduct(tx, guard, changed, broad)
}
