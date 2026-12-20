package main

import (
	"database/sql"
	"encoding/json"
)

func (p *graphPlan) recordRevision(tx *sql.Tx, s snapshot) (planReport, error) {
	var err error
	p.report.Suspended, err = stringsByRow(tx, `SELECT id FROM tasks WHERE state='claimed' AND
 (id IN (SELECT id FROM plan_nodes WHERE active=0) OR id IN
 (SELECT task_id FROM prerequisites WHERE prerequisite_id IN (SELECT id FROM plan_pending))) ORDER BY id`)
	if err != nil {
		return p.report, err
	}
	encoded, err := json.Marshal(s)
	if err != nil {
		return p.report, err
	}
	result, err := tx.Exec("UPDATE plan_config SET snapshot=? WHERE id=1 AND snapshot<>?", string(encoded), string(encoded))
	if err != nil {
		return p.report, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return p.report, err
	}
	if updated != 0 || p.report.hasChanges() {
		err = p.report.record(tx)
	}
	return p.report, err
}
