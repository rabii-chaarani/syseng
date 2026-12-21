package codexAdapter

import (
	"context"
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (c catalog) exchange(ctx context.Context, id any, operation string, request contracts.AgentCall) (contracts.WorkflowReply, error) {
	if !validAgentDispatchID(id) {
		return nil, errors.New("missing MCP request identity")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	attempt, peer, err := c.bind(ctx, id, operation)
	if err != nil {
		return nil, err
	}
	if attempt.ProfileId != c.profile || attempt.Operation != operation || attempt.Caller.Role != contracts.CallerRoleAgent || strings.TrimSpace(attempt.AttemptId) == "" {
		return nil, errors.New("MCP attempt does not match the trusted profile and operation")
	}
	client := Client{Enabled: true, Handle: func(ctx context.Context, call contracts.AgentCall) (contracts.WorkflowReply, error) {
		return exchangeDispatch(ctx, peer, contracts.AgentDispatch{Attempt: attempt, Request: call})
	}}
	requests := make(chan contracts.AgentCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	requests <- request
	if err := client.ServeOne(ctx, contracts.McpToolPort{Request: requests, Reply: replies}); err != nil {
		return nil, err
	}
	return <-replies, ctx.Err()
}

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
