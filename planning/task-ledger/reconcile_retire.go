package main

import (
	"database/sql"
	"fmt"
)

func (p *graphPlan) retire(tx *sql.Tx) error {
	for _, id := range sortedIDs(p.retained) {
		if _, current := p.nodes[id]; current {
			continue
		}
		res, err := tx.Exec("UPDATE plan_nodes SET active=0 WHERE id=? AND active=1", id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			p.report.Superseded = append(p.report.Superseded, id)
		}
	}
	return nil
}
func restoreNode(tx *sql.Tx, n node) error {
	var identity string
	if err := tx.QueryRow("SELECT identity FROM plan_nodes WHERE id=?", n.ID).Scan(&identity); err != nil {
		return err
	}
	if identity != n.Identity {
		return fmt.Errorf("changed definition under same ID: %s", n.ID)
	}
	_, err := tx.Exec("UPDATE plan_nodes SET active=1 WHERE id=? AND active=0", n.ID)
	return err
}
