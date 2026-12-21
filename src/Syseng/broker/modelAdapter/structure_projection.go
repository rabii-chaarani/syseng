package modeladapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (export modelAPIExport) projectSubmittedStructure() (contracts.SubmittedModel, error) {
	byID, err := export.structureElementIndex()
	if err != nil {
		return contracts.SubmittedModel{}, err
	}
	definitions, err := structurePartDefinitions(export.elements)
	if err != nil {
		return contracts.SubmittedModel{}, err
	}
	components := make(modelvalue.List[contracts.ComponentEvidence], 0, len(definitions))
	for _, definition := range definitions {
		components = append(components, projectStructureComponent(definition, export.elements, byID))
	}
	return contracts.SubmittedModel{Readable: true, Components: components}, nil
}
