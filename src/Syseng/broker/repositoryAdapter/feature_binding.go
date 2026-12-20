package repositoryAdapter

import (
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
