package broker

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CatalogEndpoint binds a protected profile to its own records lane.
// Plan only describes effects. The reply projection must be pure.
type CatalogEndpoint struct {
	Enabled       bool
	Profile       string
	Records       bc.ProjectRecordsPortPeer
	Policy        gateway.CurrentSourcePolicy
	ToolAvailable func(context.Context, string) (bool, error)
	Plan          func(api.AgentDispatch) ([]gateway.ProtectedEffect, func() api.WorkflowReply)
}

// CatalogDispatch receives a single invocation from authenticated broker
// routing. Publish must perform the actual protected write within the fence.
type CatalogDispatch func(context.Context, api.HostObservationPort, api.AgentDispatch, func(context.Context, api.WorkflowReply) error) error

func (e CatalogEndpoint) Dispatcher() (CatalogDispatch, error) {
	return e.dispatcher(nil)
}

func (e CatalogEndpoint) dispatcher(owner *gateway.OperationGateway) (CatalogDispatch, error) {
	if !e.Enabled || e.Profile == "" || e.Policy == nil || e.Plan == nil || e.ToolAvailable == nil || e.Records.Selection == nil || e.Records.Records == nil {
		return nil, errors.New("catalog endpoint requires enabled profile, records and workflow providers")
	}
	if owner == nil {
		owner = &gateway.OperationGateway{Records: e.Records, ToolAvailable: e.ToolAvailable, BindAgentCall: gateway.BindCatalogCall}
	}
	return func(ctx context.Context, host api.HostObservationPort, call api.AgentDispatch, publish func(context.Context, api.WorkflowReply) error) error {
		if call.Attempt.ProfileId != e.Profile || publish == nil {
			return errors.New("wrong catalog route or missing publisher")
		}
		effects, reply := e.Plan(call)
		return owner.RunProtectedAttempt(ctx, host, call, e.Policy, effects, func(fence context.Context) error {
			if reply == nil {
				return errors.New("catalog reply unavailable")
			}
			result := reply()
			if err := fence.Err(); err != nil {
				return err
			}
			return publish(fence, result)
		})
	}, nil
}
