package repositoryAdapter

import (
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const investigationUseCase = "UC06"

func validFeatureBinding(call bc.RepositoryEvidenceCall) bool {
	if call.Exchange == nil || len(call.Selection) != 1 || strings.TrimSpace(call.Selection[0]) == "" {
		return false
	}
	model := call.RelatedModel
	return model != nil && model.Scope.ProjectId == call.Scope.ProjectId &&
		strings.TrimSpace(model.Scope.SnapshotId) != "" && strings.TrimSpace(model.ModelEntry) != ""
}

// Return only evidence verified against this request. Code Evidence then
// compares action IDs with the facts returned by the model provider.
func featureLinks(call bc.RepositoryEvidenceCall, observed bc.RepositoryEvidenceResult) bc.RepositoryEvidenceResult {
	if observed.MatchedModel == nil || *observed.MatchedModel != *call.RelatedModel ||
		observed.MatchedFeatureKey == nil || *observed.MatchedFeatureKey != call.Selection[0] {
		return repositoryCallGap(call, "implementation links do not match the selected model and feature")
	}
	result := bc.RepositoryEvidenceResult{
		Scope: call.Scope, Exchange: observed.Exchange, GraphGeneration: observed.GraphGeneration,
		MatchedModel: call.RelatedModel, MatchedFeatureKey: &call.Selection[0], Gaps: slices.Clone(observed.Gaps),
	}
	for _, link := range observed.Links {
		if link.EstablishedInScope && strings.TrimSpace(link.ActionId) != "" && strings.TrimSpace(link.FunctionId) != "" {
			result.Links = append(result.Links, link)
		}
	}
	if len(result.Links) != len(observed.Links) {
		result.Gaps = append(result.Gaps, "unverified implementation link omitted")
	}
	return result
}
