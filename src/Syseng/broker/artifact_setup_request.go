package broker

import (
	"context"
	"errors"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func protectedSetup(dispatch CatalogDispatch) CatalogDispatch {
	return func(ctx context.Context, host api.HostObservationPort, call api.AgentDispatch, publish func(context.Context, api.WorkflowReply) error) error {
		if ctx == nil || publish == nil || !artifactSetupEnabled() || call.Attempt.Caller.Role != api.CallerRoleAgent || isNilContractValue(call.Request) {
			return errors.New("artifact setup unavailable")
		}
		request, _, err := setupRequest(call.Request)
		if err != nil {
			return err
		}
		call.Request = request
		return publishSetup(ctx, dispatch, host, call, publish)
	}
}
