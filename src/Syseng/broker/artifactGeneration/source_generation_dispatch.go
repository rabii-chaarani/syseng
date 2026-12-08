package artifactgeneration

import (
	"errors"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validateSourceDispatch(dispatch brokercontracts.WorkflowDispatch) error {
	caller, selected := dispatch.Caller, dispatch.ModelEvidenceSelection
	if caller.Role != sysengcontracts.CallerRoleAgent || caller.PrincipalId == "" || caller.ProjectId == "" {
		return errors.New("UC05 missing admitted caller")
	}
	if selected == nil || selected.Scope.ProjectId != caller.ProjectId || selected.Scope.SnapshotId == "" || selected.ModelEntry == "" {
		return errors.New("UC05 missing or mismatched bound model selection")
	}
	if dispatch.Attempt != nil && dispatch.Attempt.Caller != caller {
		return errors.New("UC05 attempt caller does not match the admitted caller")
	}
	return nil
}
