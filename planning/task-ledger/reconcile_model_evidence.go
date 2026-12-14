package main

import (
	"database/sql"
	"strings"
)

// Accept only the ledger baseline or an approval recorded for this particular
// slice. A matching digest somewhere in another task's evidence is insufficient.
func acceptsModel(tx *sql.Tx, id, model string, s snapshot) bool {
	var original string
	err := tx.QueryRow(`WITH RECURSIVE lineage(id) AS (VALUES(?) UNION SELECT parent FROM plan_nodes JOIN lineage ON plan_nodes.id=lineage.id)
 SELECT id FROM lineage WHERE id NOT IN (SELECT id FROM plan_nodes)`, id).Scan(&original)
	if err != nil {
		return false
	}
	id = strings.TrimSuffix(original, ".red")
	prefix := approvalKey(id)
	rows, err := tx.Query("SELECT name,value FROM metadata WHERE name LIKE 'amendment.%' ORDER BY name DESC")
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if rows.Scan(&key, &value) != nil {
			return false
		}
		if !strings.HasPrefix(key, "amendment."+prefix+".") {
			continue
		}
		if pin := scopedPin(value); pin != "" {
			return pin == model
		}
	}
	return rows.Err() == nil && model == s.Approved["revision"]
}
