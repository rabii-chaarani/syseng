package main

import (
	"database/sql"
	"strings"
)

func runTransition(tx *sql.Tx, r request, s snapshot, report planReport) (any, error) {
	var err error
	revision := report.Revision
	var result any = report
	switch r.command {
	case "audit", "reconcile", "session":
	case "delivery":
		result, err = validateDelivery(tx, r, s)
	default:
		if err = guardTransition(tx, r, s); err != nil {
			return nil, err
		}
		result, err = r.execute(tx)
		if err == nil && (r.command == "block" || strings.HasPrefix(r.command, "add-")) {
			_, err = reconcile(tx, s, revision)
		}
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}
