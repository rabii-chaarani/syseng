package repositoryAdapter

import (
	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func scopedGraphObservation(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	if observed.GraphGeneration == nil || strings.TrimSpace(*observed.GraphGeneration) == "" {
		return repositoryCallGap(call, "repository evidence graph generation is unavailable")
	}
	observed.GraphGeneration = cloneEvidenceString(observed.GraphGeneration)
	observed.EditTargets = slices.Clone(observed.EditTargets)
	observed.GoModule = nil
	if observed.Examination != nil && observed.Examination.SnapshotId != call.Scope.SnapshotId {
		observed.Examination = nil
		observed.Gaps = append(append(modelvalue.List[string](nil), observed.Gaps...), "repository examination snapshot does not match the request")
	}
	return observed
}

func repositoryGap(scope contracts.EvidenceScope, reason string) contracts.RepositoryEvidenceResult {
	return contracts.RepositoryEvidenceResult{Scope: scope, Gaps: modelvalue.List[string]{reason}}
}
