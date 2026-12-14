package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes *CodexAttemptRoutes) sendCodexReply(ctx context.Context, replies chan<- contracts.WorkflowReply, call contracts.AgentDispatch) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	reply, err := routes.reply(ctx, call)
	if err := errors.Join(err, ctx.Err()); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case replies <- reply:
		return nil
	}
}
