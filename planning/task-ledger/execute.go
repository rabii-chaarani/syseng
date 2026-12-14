package main

import (
	"database/sql"
)

func (r request) execute(tx *sql.Tx) (any, error) {
	switch r.command {
	case "show", "resume":
		return taskDetailWithSubtasks(tx, r.task)
	case "status":
		return ledgerStatus(tx)
	case "list", "ready":
		return taskList(tx, r)
	case receiptAmendment:
		return applyReceiptChecks(tx)
	case taskSubtasksAmendment:
		return applyTaskSubtasks(tx)
	default:
		return r.update(tx)
	}
}
