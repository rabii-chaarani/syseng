package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Dispatch receives one protected adapter request and routes its matched
// observation to the gateway before making the configured reply path available.
func (routes *CodexAttemptRoutes) Dispatch(ctx context.Context, agent contracts.AgentDispatchPort) error {
	call, err := receiveCodexAttempt(ctx, agent.Dispatch)
	if err != nil {
		return err
	}
	if !routes.scope.matches(call.Attempt) {
		return errors.New("Codex dispatch is outside its enrolled session")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	slot, err := routes.registerDispatch(ctx, call.Attempt)
	if err != nil {
		return err
	}
	defer routes.retireAttempt(call.Attempt.AttemptId, slot)
	detach := context.AfterFunc(ctx, slot.cancel)
	defer detach()
	if err := routes.checkCodexAttempt(ctx, slot, call); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return routes.sendCodexReply(slot.ctx, agent.Reply, call)
}
