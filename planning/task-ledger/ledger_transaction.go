package main

import (
	"context"
	"database/sql"
)

func transactOnce(db *sql.DB, r request, write bool) (any, bool, error) {
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: !write})
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	active, err := installed(tx)
	if err != nil {
		return nil, false, err
	}
	if active && !write {
		return nil, true, nil
	}
	result, err := dispatchTransaction(tx, r, active)
	if err != nil || r.command == "audit" {
		return result, false, err
	}
	return result, false, tx.Commit()
}
