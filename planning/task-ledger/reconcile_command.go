package main

import (
	"database/sql"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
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
	enabled, err := acceptanceMode(tx)
	if err != nil {
		return nil, err
	}
	if enabled {
		revision = fingerprint([]byte("syseng_acceptance_v1:" + acceptance.Revision() + revision))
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
