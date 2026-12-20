package main

import (
	"database/sql"
	"encoding/json"
)

func hashRows(tx *sql.Tx, table string, enc *json.Encoder) error {
	rows, err := tx.Query("SELECT * FROM " + table + " ORDER BY 1,2")
	if err != nil {
		return err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return err
	}
	vals := make([]any, len(cols))
	ptr := make([]any, len(cols))
	for i := range vals {
		ptr[i] = &vals[i]
	}
	for rows.Next() {
		if err = rows.Scan(ptr...); err != nil {
			return err
		}
		if err = enc.Encode(vals); err != nil {
			return err
		}
	}
	return rows.Err()
}
