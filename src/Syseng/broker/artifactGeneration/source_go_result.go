package artifactgeneration

import (
	"fmt"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoOutput(plan *sourceGoPlan) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error) {
	parts := make([]agcontracts.PartEvidence, 0, len(plan.units))
	files := make([]brokercontracts.SourceFile, 0, len(plan.units))
	for _, unit := range plan.units {
		part, file, err := sourceGoPart(unit)
		if err != nil {
			return nil, nil, err
		}
		parts = append(parts, part)
		if file != nil {
			files = append(files, *file)
		}
	}
	return parts, &agcontracts.SourceEmission{Files: files}, nil
}

func sourceGoPart(unit *sourceGoUnit) (agcontracts.PartEvidence, *brokercontracts.SourceFile, error) {
	part := agcontracts.PartEvidence{
		PartName: unit.evidence.QualifiedName, BehaviourAndDependenciesSpecified: unit.complete && !unit.blocked,
		MissingDependencies: sourceGoSortedUnique(unit.missing),
	}
	if unit.blocked {
		return part, nil, nil
	}
	contents, err := sourceGoRender(unit)
	if err != nil {
		return agcontracts.PartEvidence{}, nil, fmt.Errorf("render Go source for %s: %w", unit.evidence.QualifiedName, err)
	}
	file := &brokercontracts.SourceFile{Path: unit.path, Contents: string(contents)}
	if part.BehaviourAndDependenciesSpecified {
		part.FullFileKeys = []string{unit.path}
	} else {
		part.FallbackFileKeys = []string{unit.path}
	}
	return part, file, nil
}
