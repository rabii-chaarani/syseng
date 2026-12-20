package main

import (
	"database/sql"
	"fmt"
	"slices"
)

func (p *graphPlan) detach(tx *sql.Tx) error {
	existing, err := stringsByRow(tx, "SELECT id FROM plan_nodes")
	if err != nil {
		return err
	}
	for _, id := range existing {
		p.retained[id] = true
	}
	edges, err := queryRows(tx, func(row scanner) (pair [2]string, err error) { err = row.Scan(&pair[0], &pair[1]); return pair, err }, "SELECT consumer,producer FROM plan_edges")
	if err != nil {
		return err
	}
	for _, edge := range edges {
		deps := p.dependencies[edge[0]]
		pos := slices.Index(deps, edge[1])
		if pos < 0 {
			return fmt.Errorf("missing managed prerequisite %s -> %s", edge[0], edge[1])
		}
		p.dependencies[edge[0]] = slices.Delete(deps, pos, pos+1)
	}
	return nil
}
