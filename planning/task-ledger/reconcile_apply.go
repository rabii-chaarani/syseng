package main

import (
	"database/sql"
)

func (p *graphPlan) saveNodes(tx *sql.Tx) error {
	if err := p.retire(tx); err != nil {
		return err
	}
	// Green goes first for the immediate foreign key from its paired Red.
	for _, red := range []bool{false, true} {
		for _, id := range sortedIDs(p.nodes) {
			if (p.nodes[id].Kind == "red") != red {
				continue
			}
			if err := p.enroll(tx, p.nodes[id]); err != nil {
				return err
			}
		}
	}
	for old, next := range p.report.Successors {
		if err := p.transfer(tx, old, next); err != nil {
			return err
		}
	}
	return p.saveEdges(tx)
}
