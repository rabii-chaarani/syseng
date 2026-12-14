package modeladapter

import (
	"sort"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (p *sourceGenerationProjector) reachedUnits(roots []apiElement) []contracts.SourceGenerationUnit {
	queue := append(make([]apiElement, 0, len(roots)), roots...)
	units := make([]contracts.SourceGenerationUnit, 0, len(roots))
	visited := make(map[string]struct{}, len(roots))
	for len(queue) > 0 {
		definition := queue[0]
		queue = queue[1:]
		if _, done := visited[definition.ID]; done {
			continue
		}
		visited[definition.ID] = struct{}{}
		unit, dependencies := p.projectDefinition(definition)
		units = append(units, unit)
		queue = append(queue, p.reachedDependencies(dependencies, &units[len(units)-1])...)
	}
	sort.Slice(units, func(i, j int) bool { return units[i].QualifiedName < units[j].QualifiedName })
	return units
}

func (p *sourceGenerationProjector) reachedDependencies(ids []string, unit *contracts.SourceGenerationUnit) []apiElement {
	var dependencies []apiElement
	for _, id := range ids {
		definition, exists := p.definitions[id]
		if !exists {
			continue
		}
		if p.sourceByID[id] == "" {
			unit.UnresolvedDependencies = appendUnique(unit.UnresolvedDependencies, definition.QualifiedName)
			unit.Gaps = appendUnique(unit.Gaps, "dependency source ownership is unavailable")
			continue
		}
		dependencies = append(dependencies, definition)
	}
	return dependencies
}
