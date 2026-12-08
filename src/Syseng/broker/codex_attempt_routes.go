package broker

import (
	"context"
	"errors"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CodexAttemptRoutes connects the two independently authenticated ports to
// the gateway for one enrolled profile session.
type CodexAttemptRoutes struct {
	lifetime context.Context
	scope    CodexAttemptSession
	owner    *gateway.OperationGateway
	reply    func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error)

	mutex sync.Mutex
	slots map[string]*codexAttemptSlot
}

type codexAttemptSlot struct {
	ctx         context.Context
	cancel      context.CancelFunc
	observation *codexObservedAttempt
	dispatch    bool
	dispatchCtx context.Context
	observed    chan struct{}
	report      chan contracts.AttemptReport
}

type codexObservedAttempt struct {
	attempt contracts.AgentAttempt
	ctx     context.Context
	written *codexObservationWrite
}

func NewCodexAttemptRoutes(lifetime context.Context, scope CodexAttemptSession, owner *gateway.OperationGateway,
	reply func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error),
) (*CodexAttemptRoutes, error) {
	if lifetime == nil || !scope.valid() || owner == nil || reply == nil {
		return nil, errors.New("Codex attempt routes require an enrolled scope and gateway")
	}
	return &CodexAttemptRoutes{
		lifetime: lifetime, scope: scope, owner: owner, reply: reply,
		slots: make(map[string]*codexAttemptSlot),
	}, nil
}
