package main

import (
	"database/sql"
)

func (p *graphPlan) findSuccessors(tx *sql.Tx) error {
	active, err := stringsByRow(tx, "SELECT id FROM plan_nodes WHERE active=1 AND kind IN ('red','green') ORDER BY id")
	if err != nil {
		return err
	}
	for _, old := range active {
		if _, same := p.nodes[old]; same {
			continue
		}
		key := logicalID(old)
		for _, candidate := range sortedIDs(p.nodes) {
			if logicalID(candidate) == key {
				if p.report.Successors == nil {
					p.report.Successors = map[string]string{}
				}
				p.report.Successors[old] = candidate
			}
		}
	}
	return nil
}
