package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func explicitStringAttribute(definition apiElement, name string, byID map[string]apiElement) contracts.CategoryEvidence {
	if !hasCompletedProperty(definition, "ownedAttribute") {
		return structureCategory(false, nil)
	}
	attributes, complete := findStructureAttributes(definition.OwnedAttribute, name, byID)
	if !complete || len(attributes) != 1 {
		return structureCategory(false, nil)
	}
	return literalStringMembership(attributes[0], byID)
}
