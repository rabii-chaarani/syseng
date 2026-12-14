package main

import (
	"database/sql"
)

func (p *graphPlan) keepFindings(tx *sql.Tx) error {
	previousFindings, err := queryRows(tx, func(row scanner) (n node, err error) {
		err = row.Scan(&n.ID, &n.Parent, &n.Identity, &n.Outcome)
		return n, err
	}, "SELECT n.id,n.parent,n.identity,t.outcome FROM plan_nodes n JOIN tasks t ON n.id=t.id WHERE active=1 AND kind='revalidation'")
	if err != nil {
		return err
	}
	for _, n := range previousFindings {
		n.Kind = "revalidation"
		p.nodes[n.ID] = n
		p.depend(n.Parent, n.ID, "targeted revalidation")
		p.report.Reasons[n.ID] = n.Outcome
	}
	return nil
}
func (p *graphPlan) requireProof(id, reason string, s snapshot) {
	task := p.tasks[id]
	key := p.resolve(id, "targeted revalidation", reason+" Input digest "+scopeHash(s, task.WorkItem))
	n := p.nodes[key]
	n.Kind = "revalidation"
	p.nodes[key] = n
}
