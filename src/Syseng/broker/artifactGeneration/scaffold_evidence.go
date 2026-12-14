package artifactgeneration

import (
	"errors"
	"slices"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (e ScaffoldEvidence) validate(d ports.WorkflowDispatch) error {
	required := []string{e.InvocationID, e.Caller.PrincipalId, e.Caller.ProjectId,
		e.Requested.SnapshotKey, e.Requested.ModelEntry, e.Selection.Scope.SnapshotId, e.Selection.ModelEntry}
	if slices.Contains(required, "") || e.Caller.Role != api.CallerRoleAgent || e.Selection.Scope.ProjectId != e.Caller.ProjectId {
		return errors.New("UC04 incomplete or foreign scaffold evidence")
	}
	if e.InvocationID != d.InvocationId || e.Caller != d.Caller {
		return errors.New("UC04 evidence belongs to a different caller or invocation")
	}
	if d.Attempt != nil && d.Attempt.Caller != e.Caller {
		return errors.New("UC04 attempt caller mismatch")
	}
	return e.validateSelection(d)
}
