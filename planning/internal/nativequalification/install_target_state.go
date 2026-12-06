// Check the platform's state while holding the same reservation used for
// insertion. An existing owner may be collecting scope-specific evidence,
// so first installation must wait until the target has been returned to
// pending. Replay reads the receipt state without reversing any work.
// A receipt name collision requires investigation before applying the
// reviewed delta to a different set of records.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// validateFullTarget gates first installation on an unowned pending row and
// protects the expected verification phase on both initial and replay paths.
func validateFullTarget(row taskRow, replay bool) error {
	if !row.Phase.Valid || row.Phase.String != "verification" {
		return fmt.Errorf("native qualification conflict: task is not a verification task")
	}
	if !replay && (row.State != "pending" || row.Agent.Valid) {
		return fmt.Errorf("native qualification requires the target to be pending and unowned")
	}
	if _, err := stringList(row.VerificationCases, row.ID+" verification cases"); err != nil {
		return err
	}
	return nil
}

// receiptState rejects preexisting task-name collisions on first install and
// provides the persisted state needed to validate a progressed full task.
func receiptState(tx *sql.Tx, id string, replay bool) (string, error) {
	if replay {
		row, err := loadTask(tx, id)
		if err != nil {
			return "", err
		}
		return row.State, nil
	}
	if exists, err := loadTaskIfExists(tx, id); err == nil && exists {
		return "", fmt.Errorf("native qualification conflict: task %s already exists", id)
	} else if err != nil && err != sql.ErrNoRows {
		return "", err
	}
	return "", nil
}
