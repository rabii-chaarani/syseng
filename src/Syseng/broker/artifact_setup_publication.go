package broker

import (
	"context"
	"errors"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func publishSetup(ctx context.Context, dispatch CatalogDispatch, host api.HostObservationPort, call api.AgentDispatch, publish func(context.Context, api.WorkflowReply) error) error {
	published := false
	err := dispatch(ctx, host, call, func(fence context.Context, reply api.WorkflowReply) error {
		if !artifactSetupEnabled() || reply == nil {
			return errors.New("artifact reply unavailable")
		}
		published = true
		return publish(fence, reply)
	})
	if err == nil && !published {
		return errors.New("artifact setup denied")
	}
	return err
}
func setupRequest(request api.AgentCall) (api.AgentCall, api.ModelSelection, error) {
	switch q := contractValue(request).(type) {
	case api.GenerateComponentStructure:
		if q.Selection != nil {
			name := *q.Selection
			q.Selection = &name
		}
		return q, q.Model, nil
	case api.GenerateScaffold:
		return q, q.Model, nil
	case api.GenerateSource:
		return q, q.Model, nil
	default:
		return nil, api.ModelSelection{}, errors.New("unsupported setup operation")
	}
}
