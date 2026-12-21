package artifactgeneration

import (
	"errors"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// A contract always leaves implementation work. Never send these units to
// sourcePortableBodies or any executable backend.
func emitContracts(units []bc.SourceGenerationUnit, language string) ([]facts.PartEvidence, *facts.SourceEmission, error) {
	if len(units) == 0 {
		return nil, nil, nil
	}
	plan := sourceDeclarationPlan(units, contractLayout)
	target := contractTargets[language]
	if target.render == nil {
		return nil, nil, errors.New("unsupported contract language")
	}
	if err := checkContractUnits(plan, target); err != nil {
		return nil, nil, err
	}
	var parts []facts.PartEvidence
	emission := &facts.SourceEmission{}
	for _, u := range plan.units {
		part := facts.PartEvidence{PartName: u.evidence.QualifiedName, MissingDependencies: sourcePortableSortedUnique(u.missing)}
		if !u.blocked {
			file, err := target.render(u, u.declarations[0], target.extension)
			if err != nil {
				return nil, nil, err
			}
			emission.Files = append(emission.Files, file)
			part.FallbackFileKeys = []string{file.Path}
		}
		parts = append(parts, part)
	}
	return parts, emission, nil
}
