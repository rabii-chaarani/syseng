package repositoryAdapter

import (
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validateRepositoryRequest(call contracts.RepositoryEvidenceCall) error {
	if strings.TrimSpace(call.Scope.ProjectId) == "" || strings.TrimSpace(call.Scope.SnapshotId) == "" {
		return errors.New("requested repository scope is incomplete")
	}
	if call.Exchange != nil && (strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "") {
		return errors.New("repository evidence exchange is incomplete")
	}
	return validateRepositoryOperation(call)
}
