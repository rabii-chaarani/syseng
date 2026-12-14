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
	switch r.command {
	case "session", "delivery", "resume":
		return nil, fmt.Errorf("run audit and reconcile before %s", r.command)
	}
	return r.execute(tx)
}
