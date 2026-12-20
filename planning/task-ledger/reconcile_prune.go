package main

import (
	"database/sql"
)

func (p *graphPlan) pruneEdges(tx *sql.Tx) error {
	current, err := queryRows(tx, func(row scanner) (v link, err error) {
		err = row.Scan(&v.Consumer, &v.Producer, &v.Reason)
		return v, err
	}, "SELECT consumer,producer,reason FROM plan_edges ORDER BY 1,2")
	if err != nil {
		return err
	}
	for _, v := range current {
		k := [2]string{v.Consumer, v.Producer}
		if reason, ok := p.edges[k]; ok && reason == v.Reason {
			delete(p.edges, k)
			continue
		}
		if _, err := tx.Exec("DELETE FROM prerequisites WHERE task_id=? AND prerequisite_id=?", k[0], k[1]); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM plan_edges WHERE consumer=? AND producer=?", k[0], k[1]); err != nil {
			return err
		}
		p.report.Removed = append(p.report.Removed, v)
	}
	return nil
}
