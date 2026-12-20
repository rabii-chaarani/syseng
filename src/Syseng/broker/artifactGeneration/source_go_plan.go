package artifactgeneration

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoMakePlan(units []brokercontracts.SourceGenerationUnit) (*sourceGoPlan, error) {
	plan, err := sourceGoUnits(units)
	if err != nil {
		return nil, err
	}
	sourceGoMarkDirectoryCollisions(plan.units)
	return plan, sourceGoIndex(plan)
}

func sourceGoUnits(units []brokercontracts.SourceGenerationUnit) (*sourceGoPlan, error) {
	plan := &sourceGoPlan{symbols: make(map[string]*sourceGoDeclaration)}
	paths := make(map[string]*sourceGoUnit)
	for _, evidence := range units {
		unit, err := sourceGoLayout(evidence)
		if err != nil {
			return nil, err
		}
		if err := sourceGoRecordOutputPath(paths, unit); err != nil {
			return nil, err
		}
		plan.units = append(plan.units, unit)
	}
	slices.SortFunc(plan.units, func(a, b *sourceGoUnit) int {
		return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.evidence.QualifiedName, b.evidence.QualifiedName))
	})
	return plan, nil
}

func sourceGoRecordOutputPath(paths map[string]*sourceGoUnit, unit *sourceGoUnit) error {
	key := strings.ToLower(unit.path)
	previous := paths[key]
	if previous == nil {
		paths[key] = unit
		return nil
	}
	if previous.evidence.QualifiedName == unit.evidence.QualifiedName {
		return fmt.Errorf("duplicate source unit %q", unit.evidence.QualifiedName)
	}
	for _, collided := range []*sourceGoUnit{previous, unit} {
		sourceGoBlockUnit(collided, "ambiguous Go output path "+collided.path)
	}
	return nil
}
