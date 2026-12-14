package main

import (
	"database/sql"
)

func executePlanRevision(tx *sql.Tx, r request, s snapshot, active bool, revision string) (any, error) {
	initialMissing, err := initialPlan(tx, s, active, r)
	if err != nil {
		return nil, err
	}
	report, err := reconcile(tx, s, revision)
	if err != nil {
		return nil, err
	}
	if !active {
		report.Missing = initialMissing
	}
	return runTransition(tx, r, s, report)
}
