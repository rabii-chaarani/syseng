package artifactgeneration

import (
	"cmp"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableIndex(plan *sourcePortablePlan) {
	identities := sourcePortableIdentityCounts(plan.units)
	for _, unit := range plan.units {
		declarations := slices.Clone(unit.evidence.Declarations)
		slices.SortFunc(declarations, func(a, b brokercontracts.SourceDeclaration) int {
			return cmp.Compare(a.QualifiedName, b.QualifiedName)
		})
		for _, evidence := range declarations {
			identity := evidence.QualifiedName
			if identities[identity] > 1 {
				sourcePortableBlockUnit(unit, "duplicate source declaration: "+identity)
				plan.symbols[identity] = nil
				continue
			}
			declaration := sourcePortableIndexDeclaration(unit, evidence)
			plan.symbols[identity] = declaration
			if declaration != nil {
				unit.declarations = append(unit.declarations, declaration)
			}
		}
		sourcePortableCheckIndexedUnit(unit)
	}
}

func sourcePortableIdentityCounts(units []*sourcePortableUnit) map[string]int {
	counts := make(map[string]int)
	for _, unit := range units {
		for _, declaration := range unit.evidence.Declarations {
			counts[declaration.QualifiedName]++
		}
	}
	return counts
}
