package repositoryAdapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func repositoryGap(scope contracts.EvidenceScope, reason string) contracts.RepositoryEvidenceResult {
	return contracts.RepositoryEvidenceResult{Scope: scope, Gaps: modelvalue.List[string]{reason}}
}

func repositoryCallGap(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	result := repositoryGap(call.Scope, reason)
	result.Exchange = cloneEvidenceValue(call.Exchange)
	return result
}
