package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func projectStructureComponent(definition apiElement, elements []apiElement, byID map[string]apiElement) contracts.ComponentEvidence {
	folders := explicitStringAttribute(definition, "folders", byID)
	modules := explicitStringAttribute(definition, "modules", byID)
	parts, interfaces, usageIDs, usageComplete := effectiveStructureUsages(definition, byID)
	dependencies := structureDependencies(definition, usageIDs, usageComplete, elements, byID)
	return contracts.ComponentEvidence{
		SelectionKey:  definition.QualifiedName,
		Folders:       folders,
		Modules:       modules,
		InternalParts: parts,
		Interfaces:    interfaces,
		Dependencies:  dependencies,
	}
}
