package main

import (
	"database/sql"
)

// Distinguish tooling outside the product chain from an unassigned product
// obligation. An unresolved allocation is itself work for the coordinator.
func (p *graphPlan) accountForCoverage(tx *sql.Tx) error {
	const query = `WITH RECURSIVE upstream(id) AS (
 SELECT id FROM tasks WHERE id='Syseng.integrated-evidence'
 UNION SELECT prerequisite_id FROM prerequisites JOIN upstream ON task_id=id)
 SELECT id FROM tasks WHERE id NOT IN upstream AND id NOT IN (SELECT id FROM plan_nodes) ORDER BY id`
	ids, err := stringsByRow(tx, query)
	if err != nil {
		return err
	}
	p.report.Dispositions = map[string]string{}
	for _, id := range ids {
		t := p.tasks[id]
		if supportGroup(t.WorkItem) {
			p.report.Dispositions[id] = "Support tooling: verify against the applicable baseline and delivery evidence."
		} else {
			p.report.Dispositions[id] = "Unassigned consumer: identify applicable downstream scope before integrated acceptance."
		}
	}
	return nil
}

func supportGroup(group string) bool {
	switch group {
	case "GoCompiler", "GoVerification", "PlanGenerator", "Traceability", "DevBaseline":
		return true
	}
	return false
}
