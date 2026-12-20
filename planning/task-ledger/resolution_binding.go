package main

import (
	"database/sql"
	"encoding/json"
)

// Only the trusted amendment writer can record this digest. Cover the
// entire receipt including source tree, claim and observed artifact hash.
func currentResolution(tx *sql.Tx, t taskView, proof proofHeader, hold, grant, raw string) bool {
	if fingerprint([]byte("managedVM.R2\x00"+hold+"\x00"+raw)) != grant {
		return false
	}
	var r resolutionBinding
	if json.Unmarshal([]byte(hold), &r) != nil || !r.matches(t, proof) {
		return false
	}
	var identity string
	err := tx.QueryRow("SELECT identity FROM plan_nodes WHERE active=1 AND id=? AND kind IN ('blocker','resolution')", t.ID).Scan(&identity)
	return err == nil && identity == r.Identity
}
