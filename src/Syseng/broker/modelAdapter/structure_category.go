package modeladapter

import (
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func structureCategory(complete bool, values []string) contracts.CategoryEvidence {
	entries := append(modelvalue.List[string]{}, values...)
	slices.Sort(entries)
	entries = slices.Compact(entries)
	return contracts.CategoryEvidence{Complete: complete, Entries: entries}
}
