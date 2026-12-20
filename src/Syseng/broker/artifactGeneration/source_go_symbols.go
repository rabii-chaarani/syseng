package artifactgeneration

import (
	"cmp"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoIndex(plan *sourceGoPlan) error {
	names := make(map[string]*sourceGoDeclaration)
	for _, unit := range plan.units {
		if err := sourceGoIndexUnit(plan, unit, names); err != nil {
			return err
		}
	}
	for _, unit := range plan.units {
		sourceGoCheckRequiredDefinitions(plan, unit)
	}
	return nil
}

func sourceGoIndexUnit(plan *sourceGoPlan, unit *sourceGoUnit, names map[string]*sourceGoDeclaration) error {
	unit.modelGap = len(unit.evidence.UnresolvedDependencies) != 0
	unit.complete = !unit.blocked && !unit.modelGap && len(unit.evidence.Gaps) == 0
	unit.missing = append(unit.missing, unit.evidence.Gaps...)
	unit.missing = append(unit.missing, unit.evidence.UnresolvedDependencies...)
	declarations := slices.Clone(unit.evidence.Declarations)
	slices.SortFunc(declarations, func(a, b brokercontracts.SourceDeclaration) int {
		return cmp.Compare(a.QualifiedName, b.QualifiedName)
	})
	for _, evidence := range declarations {
		if err := sourceGoIndexDeclaration(plan, unit, evidence, names); err != nil {
			return err
		}
	}
	if len(unit.declarations) == 0 {
		unit.blocked, unit.complete = true, false
	}
	return nil
}
