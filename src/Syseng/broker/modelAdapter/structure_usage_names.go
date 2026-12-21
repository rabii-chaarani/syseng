package modeladapter

import (
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// A missing name prevents resolving this list, but the usage ID still
// identifies the dependency client and other usage categories remain valid.
func structureUsageCategory(known bool, names []string) contracts.CategoryEvidence {
	if slices.Contains(names, "") {
		return structureCategory(false, nil)
	}
	return structureCategory(known, names)
}
