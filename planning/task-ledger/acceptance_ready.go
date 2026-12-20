package main

import (
	"database/sql"
)

func readyIDs(tx *sql.Tx) ([]string, error) {
	ids, err := stringsByRow(tx, "SELECT id FROM ready_tasks")
	if err != nil {
		return nil, err
	}
	enabled, err := acceptanceMode(tx)
	if err != nil || !enabled {
		return ids, err
	}
	var pin string
	if err := tx.QueryRow("SELECT json_extract(approved,'$.revision') FROM plan_config WHERE id=1").Scan(&pin); err != nil {
		return nil, err
	}
	s := snapshot{Approved: map[string]string{"revision": pin}}
	out := ids[:0]
	for _, id := range ids {
		b, err := acceptanceFor(tx, s, id)
		if err != nil {
			return nil, err
		}
		if b == nil || b.Gap == "" {
			out = append(out, id)
		}
	}
	return out, nil
}
