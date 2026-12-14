package main

import (
	"database/sql"
	"encoding/json"
)

func (r planReport) hasChanges() bool {
	return len(r.Added)+len(r.Superseded)+len(r.Edges)+len(r.Removed)+r.Missing > 0
}
func (r planReport) record(tx *sql.Tx) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO plan_history(revision,changes) VALUES(?,?)", r.Revision, string(b))
	return err
}
