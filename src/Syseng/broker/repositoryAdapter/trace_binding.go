package repositoryAdapter

import (
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validateTraceBinding(scope contracts.EvidenceScope, binding contracts.TraceEvidenceBinding) error {
	if strings.TrimSpace(binding.SelectionKey) == "" {
		return errors.New("UC09 repository selection is incomplete")
	}
	if binding.Repository != scope {
		return errors.New("UC09 trace binding repository scope does not match the request")
	}
	if strings.TrimSpace(binding.Model.Scope.ProjectId) == "" || strings.TrimSpace(binding.Model.Scope.SnapshotId) == "" || strings.TrimSpace(binding.Model.ModelEntry) == "" {
		return errors.New("UC09 trace binding model selection is incomplete")
	}
	if binding.Model.Scope.ProjectId != scope.ProjectId {
		return errors.New("UC09 trace model selection belongs to another project")
	}
	if _, _, err := traceGraphPin(binding); err != nil {
		return err
	}
	return nil
}
