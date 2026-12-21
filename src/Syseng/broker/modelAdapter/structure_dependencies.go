package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func structureDependencies(definition apiElement, usageIDs map[string]struct{}, usageComplete bool, elements []apiElement, byID map[string]apiElement) contracts.CategoryEvidence {
	complete := usageComplete
	names := make([]string, 0)
	clientIDs := structureClientIDs(definition, usageIDs)
	for _, dependency := range elements {
		if dependency.Type != "Dependency" || dependency.IsLibraryElement {
			continue
		}
		relevant, valid := matchingDependencyClients(dependency.Client, clientIDs, byID)
		if !valid {
			complete = false
			continue
		}
		if !relevant {
			continue
		}
		suppliers, valid := qualifiedDependencySuppliers(dependency.Supplier, byID)
		if !valid {
			complete = false
			continue
		}
		names = append(names, suppliers...)
	}
	return structureCategory(complete, names)
}

func structureClientIDs(definition apiElement, usageIDs map[string]struct{}) map[string]struct{} {
	clientIDs := make(map[string]struct{}, len(usageIDs)+1)
	clientIDs[definition.ID] = struct{}{}
	for id := range usageIDs {
		clientIDs[id] = struct{}{}
	}
	return clientIDs
}
