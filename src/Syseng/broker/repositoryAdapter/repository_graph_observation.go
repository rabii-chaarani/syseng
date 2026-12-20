package repositoryAdapter

import (
	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func scopedGraphObservation(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	if observed.GraphGeneration == nil || strings.TrimSpace(*observed.GraphGeneration) == "" {
		return repositoryCallGap(call, "repository evidence graph generation is unavailable")
	}
	observed.GraphGeneration = cloneEvidenceValue(observed.GraphGeneration)
	if observed.TraceSelection != nil || observed.TraceLinks != nil {
		return repositoryCallGap(call, "unexpected trace evidence")
	}
	if call.UseCaseId == investigationUseCase {
		return featureLinks(call, observed)
	}
	if observed.MatchedModel != nil || observed.MatchedFeatureKey != nil {
		return repositoryCallGap(call, "unexpected investigation binding")
	}
	observed.EditTargets = slices.Clone(observed.EditTargets)
	observed.GoModule = nil
	return scopedRepositoryExamination(call, observed)
}
