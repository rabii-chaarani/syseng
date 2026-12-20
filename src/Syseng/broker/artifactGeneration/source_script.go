package artifactgeneration

import (
	"fmt"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func emitScriptSources(units []brokercontracts.SourceGenerationUnit, language string) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error) {
	if len(units) == 0 {
		return nil, nil, nil
	}
	extensions, ok := sourceScriptCollisionExtensions(language)
	if !ok {
		return nil, nil, fmt.Errorf("unsupported script source language %q", language)
	}
	plan, err := sourcePortableBuildPlan(units)
	if err != nil {
		return nil, nil, err
	}
	if err := sourceScriptPrevalidate(plan, language); err != nil {
		return nil, nil, err
	}
	for _, extension := range extensions {
		sourcePortableMarkCollisions(plan, extension)
	}
	return sourceScriptOutput(plan, language)
}

func sourceScriptCollisionExtensions(language string) ([]string, bool) {
	switch language {
	case "TypeScript":
		return []string{".ts"}, true
	case "JavaScript":
		return []string{".mjs", ".d.mts"}, true
	default:
		return nil, false
	}
}
