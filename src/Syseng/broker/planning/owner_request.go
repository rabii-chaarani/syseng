package planning

import (
	"errors"
	"fmt"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func readUnknownContinuationRequest(dispatch brokercontracts.WorkflowDispatch) (contracts.ContinuePlanning, error) {
	if strings.TrimSpace(dispatch.InvocationId) == "" || (dispatch.Caller.Role != contracts.CallerRoleEngineer && !(brokercontracts.PlanningAdmissionEnabled() && dispatch.Caller.Role == contracts.CallerRoleAgent)) ||
		strings.TrimSpace(dispatch.Caller.PrincipalId) == "" || strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return contracts.ContinuePlanning{}, errors.New("planning requires an authenticated engineer caller")
	}
	request, ok := dispatch.Request.(contracts.ContinuePlanning)
	if !ok {
		if pointer, pointerOK := dispatch.Request.(*contracts.ContinuePlanning); pointerOK && pointer != nil {
			request = *pointer
		} else {
			return contracts.ContinuePlanning{}, fmt.Errorf("unsupported planning workflow request %T", dispatch.Request)
		}
	}
	if strings.TrimSpace(request.RequestId) == "" {
		return contracts.ContinuePlanning{}, errors.New("planning continuation request ID is empty")
	}
	return request, nil
}
