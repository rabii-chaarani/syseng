package codexAdapter

import (
	"context"
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CatalogBinding resolves a protected host session's SDK request ID and operation
// to the independently observed attempt and a private, single-exchange broker lane.
// The lane must be retired when the supplied context ends.
type CatalogBinding func(context.Context, any, string) (contracts.AgentAttempt, contracts.AgentDispatchPortPeer, error)

func exchangeCatalog(ctx context.Context, profile string, bind CatalogBinding, id any, operation string, request contracts.AgentCall) (contracts.WorkflowReply, error) {
	if !validAgentDispatchID(id) {
		return nil, errors.New("missing MCP request identity")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	attempt, peer, err := bind(ctx, id, operation)
	if err != nil {
		return nil, err
	}
	if attempt.ProfileId != profile || attempt.Operation != operation || attempt.Caller.Role != contracts.CallerRoleAgent || strings.TrimSpace(attempt.AttemptId) == "" {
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
