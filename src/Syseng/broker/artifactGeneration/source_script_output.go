package artifactgeneration

import (
	"fmt"
	"sort"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceScriptOutput(plan *sourcePortablePlan, language string) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error) {
	parts := make([]agcontracts.PartEvidence, 0, len(plan.units))
	files := make([]brokercontracts.SourceFile, 0, len(plan.units))
	for _, unit := range plan.units {
		part, output, err := sourceScriptPart(unit, language)
		if err != nil {
			return nil, nil, fmt.Errorf("render %s source for %s: %w", language, unit.evidence.QualifiedName, err)
		}
		parts = append(parts, part)
		files = append(files, output...)
	}
	return parts, &agcontracts.SourceEmission{Files: files}, nil
}

func sourceScriptPart(unit *sourcePortableUnit, language string) (agcontracts.PartEvidence, []brokercontracts.SourceFile, error) {
	part := agcontracts.PartEvidence{
		PartName:                          unit.evidence.QualifiedName,
		BehaviourAndDependenciesSpecified: unit.complete && !unit.blocked,
	}
	if unit.blocked {
		part.MissingDependencies = sourcePortableSortedUnique(unit.missing)
		return part, nil, nil
	}
	output, err := sourceScriptRenderUnit(unit, language)
	if err != nil {
		return agcontracts.PartEvidence{}, nil, err
	}
	part.MissingDependencies = sourcePortableSortedUnique(append(append([]string(nil), unit.missing...), output.missing...))
	part.BehaviourAndDependenciesSpecified = output.complete && len(output.files) > 0
	keys := make([]string, 0, len(output.files))
	for _, file := range output.files {
		keys = append(keys, file.Path)
	}
	sort.Strings(keys)
	if part.BehaviourAndDependenciesSpecified {
		part.FullFileKeys = keys
	} else {
		part.FallbackFileKeys = keys
	}
	return part, output.files, nil
}
