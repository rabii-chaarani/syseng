// Every command reads a consistent snapshot, including the task details
// returned after a successful write. An immediate writer reserves the lock
// before reading claim state. Concurrent writers can then observe the
// claim or amendment that committed first and apply the appropriate rule.
//
// An execution error leaves the transaction open for deferred rollback.
// A successful result is returned together with the commit error, so the
// caller emits JSON only after SQLite has accepted the commit. This also
// covers failures that appear late, such as contention with a reader.
package main

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

func transact(r request) (any, error) {
	dsn, err := databaseURL(r.database, r.writes())
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: !r.writes()})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result, err := r.execute(tx)
	if err != nil {
		return nil, err
	}
	return result, tx.Commit()
}
