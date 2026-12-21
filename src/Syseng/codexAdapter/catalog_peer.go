package codexAdapter

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func exchangeDispatch(ctx context.Context, peer contracts.AgentDispatchPortPeer, dispatch contracts.AgentDispatch) (contracts.WorkflowReply, error) {
	if peer.Dispatch == nil || peer.Reply == nil {
		return nil, errors.New("missing agent dispatch peer")
	}
	if err := sendAgentDispatch(ctx, peer.Dispatch, dispatch); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case reply, ok := <-peer.Reply:
		if !ok {
			return nil, errors.New("agent dispatch reply channel is closed")
		}
		return reply, ctx.Err()
	}
}

func sendAgentDispatch(ctx context.Context, out chan<- contracts.AgentDispatch, dispatch contracts.AgentDispatch) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			err = errors.New("agent dispatch channel is closed")
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case out <- dispatch:
		return nil
	}
}
