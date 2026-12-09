package codexAdapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type sourceGenerationDispatch func(context.Context, any, contracts.AgentCall) (contracts.WorkflowReply, error)

func ServeSourceGenerationMCP(lifetime context.Context, enabled bool, dispatch func(context.Context, contracts.AgentCall) (contracts.WorkflowReply, error)) error {
	if dispatch == nil {
		return serveSourceGenerationMCP(lifetime, enabled, nil, false)
	}
	return serveSourceGenerationMCP(lifetime, enabled, func(ctx context.Context, _ any, call contracts.AgentCall) (contracts.WorkflowReply, error) {
		return dispatch(ctx, call)
	}, false)
}

// ServeSourceGenerationMCPWithBroker connects a qualified native SDK session
// to its trusted protected broker sender.
func ServeSourceGenerationMCPWithBroker(lifetime context.Context, enabled bool, sender *AgentDispatchSender) error {
	if sender == nil {
		return serveSourceGenerationMCP(lifetime, enabled, nil, false)
	}
	return serveSourceGenerationMCP(lifetime, enabled, sender.Send, false)
}

// ServeNativeDesignMCPWithBroker enables the scoped design tool alongside source generation.
func ServeNativeDesignMCPWithBroker(lifetime context.Context, sender *AgentDispatchSender) error {
	if sender == nil {
		return serveSourceGenerationMCP(lifetime, true, nil, true)
	}
	return serveSourceGenerationMCP(lifetime, true, sender.Send, true)
}
