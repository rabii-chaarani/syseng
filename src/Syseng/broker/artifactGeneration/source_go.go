package artifactgeneration

import (
	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func emitGoSources(units []brokercontracts.SourceGenerationUnit, module func(string) (sourceGoModuleIdentity, error)) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error) {
	if len(units) == 0 {
		return nil, nil, nil
	}
	plan, err := sourceGoMakePlan(units)
	if err != nil {
		return nil, nil, err
	}
	sourceGoBodies(plan)
	sourceGoPropagate(plan)
	if err := sourceGoModules(plan, module); err != nil {
		return nil, nil, err
	}
	sourceGoPropagate(plan)
	sourceGoResolveImportNames(plan)
	sourceGoPropagate(plan)
	sourceGoMarkImportCycles(plan)
	sourceGoPropagate(plan)
	sourceGoRecordBlockedReferences(plan)
	return sourceGoOutput(plan)
}

func sourceGoPropagate(plan *sourceGoPlan) {
	for sourceGoPropagatePass(plan) {
	}
}
