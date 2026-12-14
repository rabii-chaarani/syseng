// Route each command while its transaction is open. Ordinary queries and
// mutations use the same read helpers, so a freshly claimed task has the
// same fields as a subsequent show of that task.
//
// Native receipt installation adds graph edges as well as rows. Validate
// the resulting schedule and references before returning to the caller
// for commit. If an existing ledger has an invalid edge or a cycle, the
// transaction rolls back the entire amendment. The installer checks the
// target rows and digest for both first application and exact retries.
// The scheduling check here covers the full graph rather than just
// the two affected platform branches.
package main

import (
	"database/sql"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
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

func applyReceiptChecks(tx *sql.Tx) (any, error) {
	result, err := nativequalification.Install(tx)
	if err != nil {
		return nil, err
	}
	return result, verifyAmendedSchedule(tx)
}

func verifyAmendedSchedule(tx *sql.Tx) error {
	if _, err := schedule(tx); err != nil {
		return err
	}
	var invalid int
	err := tx.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&invalid)
	if err != nil {
		return err
	}
	if invalid != 0 {
		return fmt.Errorf("ledger has %d invalid foreign keys", invalid)
	}
	return nil
}
