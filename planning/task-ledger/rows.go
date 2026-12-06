// Read all results before another query uses the transaction's connection.
// A scan or iteration failure discards the partial result so a scheduler
// cannot act on an incomplete dependency graph. Empty query results
// become JSON arrays for commands that list work. The single-column form
// is shared by the queries that return IDs from the tasks and ready view.
package main

import "database/sql"

type scanner interface {
	Scan(...any) error
}

func queryRows[T any](tx *sql.Tx, read func(scanner) (T, error), query string, args ...any) ([]T, error) {
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]T, 0)
	for rows.Next() {
		value, err := read(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func stringsByRow(tx *sql.Tx, query string, args ...any) ([]string, error) {
	return queryRows(tx, func(row scanner) (value string, err error) {
		err = row.Scan(&value)
		return value, err
	}, query, args...)
}
