package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// DispatchClaudeCodeTools serves one call from the protected adapter port.
// The gateway matches attempt evidence and authorizes workflow effects.
func DispatchClaudeCodeTools(
	ctx context.Context,
	port contracts.AgentDispatchPort,
	enabled bool,
	gateway func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error),
) error {
	if !enabled {
		return errors.New("Claude Code tool dispatch is disabled")
	}
	if ctx == nil || port.Dispatch == nil || port.Reply == nil || gateway == nil {
		return errors.New("Claude Code tool dispatch requires a context, complete port, and gateway")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case dispatch, open := <-port.Dispatch:
		if !open {
			return errors.New("Claude Code tool dispatch channel is closed")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if isNilContractValue(dispatch.Request) {
			return errors.New("Claude Code tool request is nil")
		}
		reply, err := gateway(ctx, dispatch)
		if err != nil {
			return err
		}
		if isNilContractValue(reply) {
			return errors.New("Claude Code tool gateway returned a nil reply")
		}
		return sendWorkflowReply(ctx, port.Reply, reply, "Claude Code tool reply channel is closed")
	}
}
