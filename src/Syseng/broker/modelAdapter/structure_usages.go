package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func effectiveStructureUsages(definition apiElement, byID map[string]apiElement) (contracts.CategoryEvidence, contracts.CategoryEvidence, map[string]struct{}, bool) {
	var parts, ports []string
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
		switch usage.Type {
		case "PartUsage":
			parts = append(parts, usage.Name)
		case "PortUsage":
			ports = append(ports, usage.Name)
		}
	}
	return structureUsageCategory(complete, parts), structureUsageCategory(complete, ports), usageIDs, complete
}
