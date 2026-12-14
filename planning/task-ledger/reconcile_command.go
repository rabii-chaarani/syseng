package main

import (
	"database/sql"
	"fmt"
)

func runManaged(tx *sql.Tx, r request, active bool) (any, error) {
	s, err := auditInput(tx, r, active)
	if err != nil {
		return nil, err
	}
	revision, err := ledgerRevision(tx, s)
	if err != nil {
		return nil, err
	}
	if r.command == "reconcile" && revision != r.expect {
		return nil, fmt.Errorf("stale audit revision: run audit again")
	}
	result, err := executePlanRevision(tx, r, s, active, revision)
	if err != nil {
		return nil, err
	}
	after, err := auditInput(tx, r, true)
	if err != nil {
		return nil, err
	}
	if hashValue(after) != hashValue(s) {
		return nil, fmt.Errorf("planning inputs changed during reconciliation; retry")
	}
	return result, nil
}
