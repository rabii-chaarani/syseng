package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func rejectProjectedUnits(projector *sourceGenerationProjector, model *scenarioAPIModel, receipt *contracts.SourceGenerationReceipt, definitions map[string]apiElement, seen map[string]struct{}) bool {
	incompatible := false
	for index := range receipt.Units {
		unit := &receipt.Units[index]
		seen[unit.QualifiedName] = struct{}{}
		definition, exists := definitions[unit.QualifiedName]
		cause := declarationOnlyIncompatibility(projector, model, definition, exists, unit)
		if cause != "" {
			unit.Gaps = appendUnique(unit.Gaps, cause)
			incompatible = true
		}
	}
	return incompatible
}

func rejectUnopenedUnits(projector *sourceGenerationProjector, model *scenarioAPIModel, receipt *contracts.SourceGenerationReceipt, seen map[string]struct{}) bool {
	incompatible := false
	for _, definition := range projector.definitions {
		if _, exists := seen[definition.QualifiedName]; exists {
			continue
		}
		unit, _ := projector.projectDefinition(definition)
		cause := declarationOnlyIncompatibility(projector, model, definition, true, &unit)
		if cause != "" {
			unit.Gaps = appendUnique(unit.Gaps, cause)
			receipt.Units = append(receipt.Units, unit)
			incompatible = true
		}
	}
	return incompatible
}
