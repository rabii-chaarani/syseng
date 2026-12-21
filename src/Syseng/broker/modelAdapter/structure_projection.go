package modeladapter

import (
	"encoding/json"
	"errors"
	"slices"
	"sort"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (export modelAPIExport) projectSubmittedStructure() (contracts.SubmittedModel, error) {
	byID, err := export.structureElementIndex()
	if err != nil {
		return contracts.SubmittedModel{}, err
	}
	definitions := make([]apiElement, 0)
	seenNames := make(map[string]struct{})
	for _, element := range export.elements {
		if element.Type != "PartDefinition" || element.IsLibraryElement {
			continue
		}
		if element.ID == "" || element.QualifiedName == "" {
			return contracts.SubmittedModel{}, errors.New("OpenSysML part definition identity was incomplete")
		}
		if _, duplicate := seenNames[element.QualifiedName]; duplicate {
			return contracts.SubmittedModel{}, errors.New("OpenSysML part definition qualified name was duplicated")
		}
		seenNames[element.QualifiedName] = struct{}{}
		definitions = append(definitions, element)
	}
	sort.Slice(definitions, func(i, j int) bool {
		return definitions[i].QualifiedName < definitions[j].QualifiedName
	})
	components := make(modelvalue.List[contracts.ComponentEvidence], 0, len(definitions))
	for _, definition := range definitions {
		folders := explicitStringAttribute(definition, "folders", byID)
		modules := explicitStringAttribute(definition, "modules", byID)
		parts, interfaces, usageIDs, usageComplete := effectiveStructureUsages(definition, byID)
		dependencies := structureDependencies(definition, usageIDs, usageComplete, export.elements, byID)
		components = append(components, contracts.ComponentEvidence{
			SelectionKey:  definition.QualifiedName,
			Folders:       folders,
			Modules:       modules,
			InternalParts: parts,
			Interfaces:    interfaces,
			Dependencies:  dependencies,
		})
	}
	return contracts.SubmittedModel{Readable: true, Components: components}, nil
}

func (export modelAPIExport) structureElementIndex() (map[string]apiElement, error) {
	byID := make(map[string]apiElement, len(export.elements)+len(export.libraryReferences))
	for _, group := range [][]apiElement{export.elements, export.libraryReferences} {
		for _, element := range group {
			if element.ID == "" || element.Type == "" {
				return nil, errors.New("OpenSysML structure element identity was incomplete")
			}
			if _, duplicate := byID[element.ID]; duplicate {
				return nil, errors.New("OpenSysML structure element identifier was duplicated")
			}
			byID[element.ID] = element
		}
	}
	return byID, nil
}

func explicitStringAttribute(definition apiElement, name string, byID map[string]apiElement) contracts.CategoryEvidence {
	if !hasCompletedProperty(definition, "ownedAttribute") {
		return structureCategory(false, nil)
	}
	var attributes []apiElement
	complete := true
	for _, reference := range definition.OwnedAttribute {
		attribute, ok := byID[reference.ID]
		if reference.ID == "" || !ok || attribute.Type != "AttributeUsage" || attribute.Name == "" {
			complete = false
			continue
		}
		if attribute.Name == name {
			attributes = append(attributes, attribute)
		}
	}
	if !complete || len(attributes) > 1 {
		return structureCategory(false, nil)
	}
	if len(attributes) == 0 {
		return structureCategory(false, nil)
	}
	return literalStringMembership(attributes[0], byID)
}

func literalStringMembership(attribute apiElement, byID map[string]apiElement) contracts.CategoryEvidence {
	var valueReference apiReference
	if len(attribute.Value) == 0 || json.Unmarshal(attribute.Value, &valueReference) != nil || valueReference.ID == "" {
		return structureCategory(false, nil)
	}
	expression, ok := byID[valueReference.ID]
	if !ok {
		return structureCategory(false, nil)
	}
	switch expression.Type {
	case "NullExpression":
		return structureCategory(true, nil)
	case "LiteralString":
		value, ok := literalStringValue(expression)
		if !ok {
			return structureCategory(false, nil)
		}
		return structureCategory(true, []string{value})
	case "OperatorExpression":
		if expression.Operator != "," || len(expression.Argument) == 0 {
			return structureCategory(false, nil)
		}
		values := make([]string, 0, len(expression.Argument))
		for _, reference := range expression.Argument {
			argument, ok := byID[reference.ID]
			if reference.ID == "" || !ok || argument.Type != "LiteralString" {
				return structureCategory(false, nil)
			}
			value, ok := literalStringValue(argument)
			if !ok {
				return structureCategory(false, nil)
			}
			values = append(values, value)
		}
		return structureCategory(true, values)
	default:
		return structureCategory(false, nil)
	}
}

func literalStringValue(element apiElement) (string, bool) {
	var value string
	if len(element.Value) == 0 || json.Unmarshal(element.Value, &value) != nil {
		return "", false
	}
	return value, true
}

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
		switch usage.Type {
		case "PartUsage":
			if usage.Name == "" {
				complete = false
				continue
			}
			partNames = append(partNames, usage.Name)
		case "PortUsage":
			if usage.Name == "" {
				complete = false
				continue
			}
			portNames = append(portNames, usage.Name)
		}
	}
	return structureCategory(complete, partNames), structureCategory(complete, portNames), usageIDs, complete
}

func structureDependencies(definition apiElement, usageIDs map[string]struct{}, usageComplete bool, elements []apiElement, byID map[string]apiElement) contracts.CategoryEvidence {
	complete := usageComplete
	names := make([]string, 0)
	clientIDs := make(map[string]struct{}, len(usageIDs)+1)
	clientIDs[definition.ID] = struct{}{}
	for id := range usageIDs {
		clientIDs[id] = struct{}{}
	}
	for _, dependency := range elements {
		if dependency.Type != "Dependency" || dependency.IsLibraryElement {
			continue
		}
		if len(dependency.Client) == 0 {
			complete = false
			continue
		}
		relevant := false
		invalidClient := false
		for _, client := range dependency.Client {
			if client.ID == "" {
				invalidClient = true
				continue
			}
			if _, ok := byID[client.ID]; !ok {
				invalidClient = true
				continue
			}
			if _, ok := clientIDs[client.ID]; ok {
				relevant = true
			}
		}
		if invalidClient {
			complete = false
			continue
		}
		if !relevant {
			continue
		}
		if len(dependency.Supplier) == 0 {
			complete = false
			continue
		}
		for _, supplier := range dependency.Supplier {
			if supplier.ID == "" {
				complete = false
				continue
			}
			element, ok := byID[supplier.ID]
			if !ok || element.QualifiedName == "" {
				complete = false
				continue
			}
			names = append(names, element.QualifiedName)
		}
	}
	return structureCategory(complete, names)
}

func structureCategory(complete bool, values []string) contracts.CategoryEvidence {
	entries := append(modelvalue.List[string]{}, values...)
	slices.Sort(entries)
	entries = slices.Compact(entries)
	return contracts.CategoryEvidence{Complete: complete, Entries: entries}
}
