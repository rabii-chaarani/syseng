package nativequalification

import (
	"slices"
	"strings"
)

// expectedPrerequisites records each deployment's original ordered assembly,
// IPC, and worker edges so copying cannot silently accept a changed baseline.
func expectedPrerequisites(fullID string) ([]prerequisite, bool) {
	switch fullID {
	case "MacOSAppleSilicon.verify":
		return []prerequisite{{ID: "MacOSAppleSilicon.ipc", Position: 1}, {ID: "MacOSAppleSilicon.worker", Position: 2}, {ID: "Syseng.assemble", Position: 3}}, true
	case "WindowsX64.verify":
		return []prerequisite{{ID: "Syseng.assemble", Position: 1}, {ID: "WindowsX64.ipc", Position: 2}, {ID: "WindowsX64.worker", Position: 3}}, true
	default:
		return nil, false
	}
}

// receiptID derives a receipt task's stable name from its full platform task.
func receiptID(fullID string) string {
	return strings.TrimSuffix(fullID, ".verify") + ".UC02SaveReceipts.verify"
}

// nextPosition appends a new edge after every original prerequisite.
func nextPosition(edges []prerequisite) int64 {
	var max int64
	for _, edge := range edges {
		if edge.Position > max {
			max = edge.Position
		}
	}
	return max + 1
}

// samePrerequisites compares IDs and positions because both define plan order.
func samePrerequisites(left, right []prerequisite) bool {
	return slices.Equal(left, right)
}
