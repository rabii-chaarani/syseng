package main

import (
	"database/sql"
)

func reconcile(tx *sql.Tx, s snapshot, revision string) (planReport, error) {
	p, base, err := newGraph(tx)
	if err != nil {
		return planReport{}, err
	}
	p.report.Revision = revision
	p.report.Approved = s.Approved["revision"]
	p.report.Model = s.Model
	p.report.Source = hashValue(s.Files)
	p.report.Manifest = s.ManifestModel
	if err := tx.QueryRow("SELECT count(*) FROM tasks WHERE id NOT IN (SELECT task_id FROM task_subtasks)").Scan(&p.report.Missing); err != nil {
		return p.report, err
	}
	if err = p.build(tx, base, s); err != nil {
		return p.report, err
	}
	if err = p.accountForCoverage(tx); err != nil {
		return p.report, err
	}
	if _, err = applyTaskSubtasks(tx); err != nil {
		return p.report, err
	}
	return p.recordRevision(tx, s)
}
