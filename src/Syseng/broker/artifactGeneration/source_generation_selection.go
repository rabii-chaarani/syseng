package artifactgeneration

import (
	"errors"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validateSourceSelection(dispatch brokercontracts.WorkflowDispatch) error {
	selected, failure := dispatch.ModelEvidenceSelection, dispatch.SourceGenerationSelectionReadFailure
	if (selected == nil) == (failure == nil) {
		return errors.New("UC05 missing or mismatched bound model selection")
	}
	if selected != nil {
		if selected.Scope.ProjectId != dispatch.Caller.ProjectId || selected.Scope.SnapshotId == "" || selected.ModelEntry == "" {
			return errors.New("UC05 missing or mismatched bound model selection")
		}
		return nil
	}
	if strings.TrimSpace(dispatch.Caller.PrincipalId) == "" || strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return errors.New("UC05 selection read failure is missing the admitted caller")
	}
	return validateSourceReadFailure(dispatch, failure)
}
