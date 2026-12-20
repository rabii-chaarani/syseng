package main

import (
	"database/sql"
)

func transact(r request) (any, error) {
	// Existing ledgers retain their original read-only command behaviour.
	write := r.writes()
	for {
		dsn, err := databaseURL(r.database, write)
		if err != nil {
			return nil, err
		}
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		result, reopen, err := transactOnce(db, r, write)
		db.Close()
		if reopen {
			write = true
			continue
		}
		return result, err
	}
}
