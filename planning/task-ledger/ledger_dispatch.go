package main

import (
	"database/sql"
	"fmt"
)

func dispatchTransaction(tx *sql.Tx, r request, active bool) (any, error) {
	if r.command == "release" {
		return r.execute(tx)
	}
	if active || r.command == "audit" || r.command == "reconcile" {
		return runManaged(tx, r, active)
	}
	enabled, err := acceptanceMode(tx)
	if err != nil {
		return nil, err
	}
	if enabled && (r.command == "ready" || r.command == "claim" || r.command == "complete") {
		return nil, fmt.Errorf("reconcile before acceptance dispatch")
	}
	switch r.command {
	case "session", "delivery", "resume":
		return nil, fmt.Errorf("run audit and reconcile before %s", r.command)
	}
	return r.execute(tx)
}
