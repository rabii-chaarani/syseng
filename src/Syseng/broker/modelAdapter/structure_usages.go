package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func effectiveStructureUsages(definition apiElement, byID map[string]apiElement) (contracts.CategoryEvidence, contracts.CategoryEvidence, map[string]struct{}, bool) {
	partNames := make([]string, 0)
	portNames := make([]string, 0)
	usageIDs := make(map[string]struct{}, len(definition.EffectiveUsage))
	complete := hasCompletedProperty(definition, "usage")
	for _, reference := range definition.EffectiveUsage {
		usage, ok := byID[reference.ID]
		if reference.ID == "" || !ok {
			complete = false
			continue
		}
		usageIDs[usage.ID] = struct{}{}
		if usage.IsLibraryElement {
			continue
		}
		if !appendEffectiveUsageName(usage, &partNames, &portNames) {
			complete = false
		}
	}
	return structureCategory(complete, partNames), structureCategory(complete, portNames), usageIDs, complete
}
