package broker

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CatalogEndpoint binds a protected profile to its own records lane. Resolve
// supplies the dispatch identity and independent observation port for one SDK
// request. Plan only describes effects. The reply projection must be pure.
type CatalogEndpoint struct {
	Enabled       bool
	Profile       string
	Records       bc.ProjectRecordsPortPeer
	Policy        gateway.CurrentSourcePolicy
	ToolAvailable func(context.Context, string) (bool, error)
	Resolve       func(context.Context, any, string) (api.AgentAttempt, api.HostObservationPort, error)
	Plan          func(api.AgentDispatch) ([]gateway.ProtectedEffect, func() api.WorkflowReply)
}

func (e CatalogEndpoint) Server() (*mcp.Server, error) {
	if !e.Enabled {
		return codexAdapter.NewCatalogServer(false, e.Profile, nil)
	}
	if e.Policy == nil || e.Resolve == nil || e.Plan == nil || e.ToolAvailable == nil || e.Records.Selection == nil || e.Records.Records == nil {
		return nil, errors.New("catalog endpoint requires protected session and workflow providers")
	}
	owner := &gateway.OperationGateway{Records: e.Records, ToolAvailable: e.ToolAvailable, BindAgentCall: gateway.BindCatalogCall}
	return codexAdapter.NewCatalogServer(true, e.Profile, func(ctx context.Context, id any, operation string) (api.AgentAttempt, api.AgentDispatchPortPeer, error) {
		attempt, host, err := e.Resolve(ctx, id, operation)
		if err != nil {
			return api.AgentAttempt{}, api.AgentDispatchPortPeer{}, err
		}
		calls := make(chan api.AgentDispatch)
		replies := make(chan api.WorkflowReply, 1)
		go func() {
			defer close(replies)
			select {
			case <-ctx.Done():
				return
			case call := <-calls:
				effects, reply := e.Plan(call)
				// The peer closes without a result on any refusal or failed settlement.
				_ = owner.RunProtectedAttempt(ctx, host, call, e.Policy, effects, func(fence context.Context) error {
					if reply == nil {
						return errors.New("catalog reply unavailable")
					}
					result := reply()
					if err := fence.Err(); err != nil {
						return err
					}
					replies <- result
					return nil
				})
			}
		}()
		return attempt, api.AgentDispatchPortPeer{Dispatch: calls, Reply: replies}, nil
	})
}
