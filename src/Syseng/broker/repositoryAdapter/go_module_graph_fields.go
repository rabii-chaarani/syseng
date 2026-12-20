package repositoryAdapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func hasModuleGraphFields(observed contracts.RepositoryEvidenceResult) bool {
	return observed.GraphGeneration != nil || len(observed.Features) != 0 ||
		len(observed.Links) != 0 || observed.Change != nil || observed.Dependencies != nil || len(observed.EditTargets) != 0
}
