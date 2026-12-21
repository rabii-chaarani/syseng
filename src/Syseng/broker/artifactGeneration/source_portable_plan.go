package artifactgeneration

import (
	"cmp"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableBuildPlan(evidence []brokercontracts.SourceGenerationUnit) (*sourcePortablePlan, error) {
	plan := sourceDeclarationPlan(evidence, sourcePortableLayoutUnit)
	sourcePortableBodies(plan)
	return plan, nil
}

func sourceDeclarationPlan(evidence []brokercontracts.SourceGenerationUnit, layout func(brokercontracts.SourceGenerationUnit) *sourcePortableUnit) *sourcePortablePlan {
	plan := &sourcePortablePlan{symbols: make(map[string]*sourcePortableDeclaration)}
	names := make(map[string][]*sourcePortableUnit)
	for _, input := range evidence {
		unit := layout(input)
		plan.units = append(plan.units, unit)
		names[input.QualifiedName] = append(names[input.QualifiedName], unit)
	}
	for name, duplicates := range names {
		if len(duplicates) < 2 {
			continue
		}
		for _, unit := range duplicates {
			sourcePortableBlockUnit(unit, "duplicate source unit: "+name)
		}
	}
	slices.SortStableFunc(plan.units, func(a, b *sourcePortableUnit) int {
		return cmp.Compare(a.evidence.QualifiedName, b.evidence.QualifiedName)
	})
	sourcePortableIndex(plan)
	return plan
}
