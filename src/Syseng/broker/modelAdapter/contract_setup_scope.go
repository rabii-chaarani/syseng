package modeladapter

import (
	"sort"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func restrictToDeclarationOnlyScope(projector *sourceGenerationProjector, model *scenarioAPIModel, receipt *contracts.SourceGenerationReceipt) {
	definitions := make(map[string]apiElement, len(projector.definitions))
	for _, definition := range projector.definitions {
		definitions[definition.QualifiedName] = definition
	}
	unitIndexes := make(map[string]struct{}, len(receipt.Units))
	incompatible := rejectProjectedUnits(projector, model, receipt, definitions, unitIndexes)
	incompatible = rejectUnopenedUnits(projector, model, receipt, unitIndexes) || incompatible
	incompatible = rejectPackageBehavior(projector, receipt) || incompatible
	if incompatible {
		for index := range receipt.Units {
			receipt.Units[index].Declarations = []contracts.SourceDeclaration{}
		}
	}
	sort.Slice(receipt.Units, func(i, j int) bool {
		return receipt.Units[i].QualifiedName < receipt.Units[j].QualifiedName
	})
}
