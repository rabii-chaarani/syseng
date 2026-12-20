package main

import (
	"database/sql"
	"fmt"
	"sort"
)

func (p *graphPlan) saveEdges(tx *sql.Tx) error {
	if err := p.pruneEdges(tx); err != nil {
		return err
	}
	for k, reason := range p.edges {
		p.report.Edges = append(p.report.Edges, link{k[0], k[1], reason})
	}
	sort.Slice(p.report.Edges, func(i, j int) bool {
		a, b := p.report.Edges[i], p.report.Edges[j]
		if a.Consumer == b.Consumer {
			return a.Producer < b.Producer
		}
		return a.Consumer < b.Consumer
	})
	for _, v := range p.report.Edges {
		_, err := tx.Exec(`INSERT INTO prerequisites SELECT ?,?,coalesce(max(position),0)+1 FROM prerequisites WHERE task_id=?`, v.Consumer, v.Producer, v.Consumer)
		if err != nil {
			return fmt.Errorf("edge %s requires %s: %w", v.Consumer, v.Producer, err)
		}
		if _, err = tx.Exec("INSERT INTO plan_edges VALUES(?,?,?)", v.Consumer, v.Producer, v.Reason); err != nil {
			return err
		}
	}
	return verifyAmendedSchedule(tx)
}
