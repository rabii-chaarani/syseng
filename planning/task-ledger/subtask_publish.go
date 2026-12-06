// Hash the previously authenticated group bytes with the new rows. The
// transaction commits the appended definitions and the digest together.
package main

import (
	"database/sql"
	"slices"
)

func publishTaskSubtasksDigest(tx *sql.Tx, state taskSubtaskState, added []taskSubtasksEntry) (string, error) {
	entries := slices.Concat(state.Entries, added)
	digest, err := taskSubtasksDigest(state.Pins, entries)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(`INSERT INTO metadata(name,value) VALUES(?,?)
		ON CONFLICT(name) DO UPDATE SET value=excluded.value`, taskSubtasksKey, digest)
	return digest, err
}
