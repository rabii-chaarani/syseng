package main

import (
	"database/sql"
)

// Resolve identities after every rule has contributed its nodes. A supplier
// changing version rewires consumers without mutating their original evidence.
func (p *graphPlan) versioned(tx *sql.Tx) error {
	paths := map[string]string{}
	for _, id := range sortedIDs(p.nodes) {
		n := p.nodes[id]
		if n.Kind != "green" || !p.retained[id] {
			continue
		}
		var old string
		if err := tx.QueryRow("SELECT identity FROM plan_nodes WHERE id=?", id).Scan(&old); err != nil {
			return err
		}
		if old == n.Identity {
			continue
		}
		next := id + "." + n.Identity[:16]
		paths[id] = next
		paths[id+".red"] = next + ".red"
	}
	p.aliases(paths)
	return p.findSuccessors(tx)
}
