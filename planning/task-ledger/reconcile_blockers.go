package main

import (
	"database/sql"
)

func (p *graphPlan) blockers(tx *sql.Tx) error {
	rows, err := tx.Query("SELECT n.id,n.parent,n.identity,t.outcome FROM plan_nodes n JOIN tasks t ON n.id=t.id WHERE n.active=1 AND n.kind='blocker'")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var n node
		if err := rows.Scan(&n.ID, &n.Parent, &n.Identity, &n.Outcome); err != nil {
			return err
		}
		n.Kind = "blocker"
		p.nodes[n.ID] = n
		p.report.Reasons[n.ID] = n.Outcome
		p.depend(n.Parent, n.ID, "recorded blocker")
	}
	p.recordBlockers()
	return rows.Err()
}
func (p *graphPlan) recordBlockers() {
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if t.State != "blocked" || t.Blocker == nil {
			continue
		}
		key := p.resolve(id, "recorded blocker", "Supply targeted evidence resolving: "+*t.Blocker)
		n := p.nodes[key]
		n.Kind = "blocker"
		p.nodes[key] = n
	}
}
