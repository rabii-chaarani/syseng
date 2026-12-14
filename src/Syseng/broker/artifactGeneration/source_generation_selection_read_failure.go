package artifactgeneration

import (
	"errors"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validateSourceReadFailure(dispatch brokercontracts.WorkflowDispatch, failure *brokercontracts.SourceGenerationSelectionReadFailure) error {
	if failure == nil {
		return errors.New("UC05 selection read failure is missing")
	}
	if dispatch.DesignReviewReadFailure != nil {
		return errors.New("UC05 unexpected design review selection receipt")
	}
	if strings.TrimSpace(dispatch.InvocationId) == "" || failure.Exchange.InvocationId != dispatch.InvocationId ||
		strings.TrimSpace(failure.Exchange.RequestId) == "" {
		return errors.New("UC05 selection read failure does not match this invocation")
	}
	observation := failure.Observation
	if observation.Scope.ProjectId != dispatch.Caller.ProjectId || strings.TrimSpace(observation.Scope.SnapshotId) == "" || strings.TrimSpace(observation.Reason) == "" || !isCanonicalSourceSelectionEntry(failure.ModelEntry) {
		return errors.New("UC05 selection read failure is missing verified scope, entry, or reason")
	}
	return nil
}
