package artifactgeneration

import (
	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func emitRustSources(units []brokercontracts.SourceGenerationUnit) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error) {
	if len(units) == 0 {
		return nil, nil, nil
	}
	plan, err := sourcePortableBuildPlan(units)
	if err != nil {
		return nil, nil, err
	}
	sourceRustValidate(plan)
	sourcePortableMarkCollisions(plan, ".rs")
	parts := make([]agcontracts.PartEvidence, 0, len(plan.units))
	files := make([]brokercontracts.SourceFile, 0, len(plan.units))
	for _, unit := range plan.units {
		part, file, err := sourceRustRenderUnit(unit)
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

func sourceRustValidate(plan *sourcePortablePlan) {
	for _, unit := range plan.units {
		if !unit.blocked {
			sourceRustValidateUnit(unit)
		}
	}
}
