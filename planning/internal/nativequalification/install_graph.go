// The live install targets the recorded full verifiers for the two approved
// native platforms. Compare their current edges with the expected ordered
// assembly, IPC and worker prerequisites before inheriting those edges.
// A changed input graph calls for a reviewed amendment to that scope.
//
// On replay the receipt edge belongs to the full verifier, and only the
// original edges belong to the receipt check. Preserve each existing
// position because handoff and evidence can refer to the original order.
// Verify the position of the new edge so a retargeted or reordered graph
// cannot appear identical to the planned amendment. Each platform copies
// only its own dependencies, preserving independent readiness.
package nativequalification

import (
	"database/sql"
	"fmt"
)

// platformPrerequisites admits only the reviewed three-edge platform order.
// During replay it permits the one expected receipt edge but never includes it
// in the set copied onto the receipt task.
func platformPrerequisites(tx *sql.Tx, full taskRow, replay bool) ([]prerequisite, error) {
	expected, ok := expectedPrerequisites(full.ID)
	if !ok {
		return nil, fmt.Errorf("native qualification conflict: unsupported target %s", full.ID)
	}
	actual, err := loadPrerequisites(tx, full.ID)
	if err != nil {
		return nil, err
	}
	original := make([]prerequisite, 0, len(actual))
	var receipt prerequisite
	for _, edge := range actual {
		if edge.ID == receiptID(full.ID) {
			receipt = edge
			continue
		}
		original = append(original, edge)
	}
	if !replay && len(original) != len(actual) {
		return nil, fmt.Errorf("native qualification conflict: unexpected receipt prerequisite for %s", full.ID)
	}
	if !samePrerequisites(original, expected) {
		return nil, fmt.Errorf("native qualification conflict: unexpected platform prerequisites for %s", full.ID)
	}
	if receipt.ID != "" && receipt.Position != nextPosition(original) {
		return nil, fmt.Errorf("native qualification conflict: unexpected receipt prerequisite position for %s", full.ID)
	}
	return original, nil
}
