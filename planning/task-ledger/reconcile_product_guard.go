package main

import (
	"database/sql"
)

func (p *graphPlan) guardProduct(tx *sql.Tx, guard string, changed map[string]bool, broad bool) error {
	for _, id := range sortedIDs(p.tasks) {
		t := p.tasks[id]
		if p.retained[id] || t.State == "completed" || t.WorkItem == "PlanGenerator" {
			continue
		}
		view, err := readTask(tx, id)
		if err != nil {
			return err
		}
		if broad || affectedCase(id, view.VerificationCases, changed) {
			p.depend(id, guard, "unapproved model inputs")
		}
	}
	p.guardGenerated(guard, changed, broad)
	return nil
}
