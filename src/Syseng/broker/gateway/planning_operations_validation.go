package gateway

import (
	"context"
	"errors"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validatePlanningContinuation(ctx context.Context, gateway *OperationGateway, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) error {
	if ctx == nil {
		return errors.New("context is nil")
	}
	if gateway == nil {
		return errors.New("operation gateway is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if (caller.Role != contracts.CallerRoleEngineer && !(brokercontracts.PlanningAdmissionEnabled() && caller.Role == contracts.CallerRoleAgent)) || strings.TrimSpace(caller.PrincipalId) == "" ||
		strings.TrimSpace(caller.ProjectId) == "" || strings.TrimSpace(request.RequestId) == "" {
		return errors.New("planning continuation requires an authenticated engineer and request ID")
	}
	if gateway.Plans.Dispatch == nil || gateway.Plans.Staged == nil {
		return errors.New("planning workflow port is incomplete")
	}
	return nil
}
