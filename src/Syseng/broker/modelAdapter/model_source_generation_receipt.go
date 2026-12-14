package modeladapter

import (
	"sort"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func projectSourceGeneration(root, entry string, sources []string, model *scenarioAPIModel, selection contracts.BoundModelSelection) (contracts.SourceGenerationReceipt, error) {
	projector, err := newSourceGenerationProjector(root, sources, model)
	if err != nil {
		return contracts.SourceGenerationReceipt{}, err
	}
	roots := projector.entryDefinitions(entry)
	units := projector.reachedUnits(roots)
	return contracts.SourceGenerationReceipt{Selection: selection, Units: units}, nil
}

func (p *sourceGenerationProjector) entryDefinitions(entry string) []apiElement {
	roots := make([]apiElement, 0)
	for id, definition := range p.definitions {
		if p.sourceByID[id] == entry {
			roots = append(roots, definition)
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].QualifiedName < roots[j].QualifiedName })
	return roots
}
