package codexAdapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type sourceGenerationDispatch func(context.Context, any, contracts.AgentCall) (contracts.WorkflowReply, error)

func ServeSourceGenerationMCP(lifetime context.Context, enabled bool, dispatch func(context.Context, contracts.AgentCall) (contracts.WorkflowReply, error)) error {
	if dispatch == nil {
		return serveSourceGenerationMCP(lifetime, enabled, nil)
	}
	return serveSourceGenerationMCP(lifetime, enabled, func(ctx context.Context, _ any, call contracts.AgentCall) (contracts.WorkflowReply, error) {
		return dispatch(ctx, call)
	})
}

// ServeSourceGenerationMCPWithBroker connects a qualified native SDK session
// to its trusted protected broker sender.
func ServeSourceGenerationMCPWithBroker(lifetime context.Context, enabled bool, sender *AgentDispatchSender) error {
	if sender == nil {
		return serveSourceGenerationMCP(lifetime, enabled, nil)
	}
	return serveSourceGenerationMCP(lifetime, enabled, sender.Send)
}
