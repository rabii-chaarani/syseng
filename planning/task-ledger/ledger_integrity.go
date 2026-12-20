package main

import (
	"database/sql"
	"fmt"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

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
