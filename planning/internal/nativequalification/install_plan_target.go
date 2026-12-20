// Construct the delta for one platform after confirming the full verifier
// and receipt row are in compatible states. Initial installation requires
// the unowned pending full task. A replay can see later progress, but a
// platform that advanced must still have completed its own receipt check.
//
// Use the original ordered graph to build the new receipt task and the
// final verifier prerequisites side by side. The final prerequisite is
// the receipt for this platform alone. That association lets the two
// qualifications proceed on different native builds without allowing
// one receipt to unlock the other platform. Retain the full task
// definition for exact verification and historical lookup.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// planTarget combines an unchanged platform verifier with copied original
// prerequisites and a receipt task bound to the pinned UC02 evidence.
func planTarget(tx *sql.Tx, target Target, source uc02Selection, position taskPosition, replay bool) (plannedTarget, error) {
	full, err := loadTask(tx, target.Full)
	if err != nil {
		return plannedTarget{}, err
	}
	if err := validateFullTarget(full, replay); err != nil {
		return plannedTarget{}, fmt.Errorf("%s: %w", target.Full, err)
	}
	receiptState, err := receiptState(tx, target.Receipt, replay)
	if err != nil {
		return plannedTarget{}, err
	}
	originalEdges, err := platformPrerequisites(tx, full, replay)
	if err != nil {
		return plannedTarget{}, err
	}
	if replay && full.State != "pending" && receiptState != "completed" {
		return plannedTarget{}, fmt.Errorf("native qualification conflict: %s progressed before its receipt prerequisite completed", target.Full)
	}
	receipt, err := planReceipt(full, target, source, position)
	if err != nil {
		return plannedTarget{}, err
	}
	expectedFull := append(append([]prerequisite{}, originalEdges...), prerequisite{ID: target.Receipt, Position: nextPosition(originalEdges)})
	return plannedTarget{
		Target: target, FullDefinition: full.definition(), Receipt: receipt,
		CopiedPrerequisites: originalEdges, ExpectedFullEdges: expectedFull,
	}, nil
}
