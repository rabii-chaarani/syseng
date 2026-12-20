package engineeradmission

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// EarlyIntent is an invocation-local capability, never a serialized claim.
type EarlyIntent struct {
	live     context.Context
	dispatch ports.WorkflowDispatch
	target   ports.UC01EarlyTarget
	used     *atomic.Bool
}

// ConsumeEarlySimulation seals the exact protected delivery and the ID
// assigned by the gateway. No owner-supplied dispatch can mint an intent.
func ConsumeEarlySimulation(ctx context.Context, payload []byte, project string, assign func() (string, error)) (*EarlyIntent, error) {
	caller, request, err := consumeEarlyEnvelope(ctx, payload)
	if err != nil {
		return nil, err
	}
	if caller.ProjectId != project || strings.TrimSpace(caller.PrincipalId) == "" {
		return nil, errors.New("engineer is outside the early simulation project")
	}
	id, err := assign()
	if err != nil {
		return nil, err
	}
	return &EarlyIntent{
		live: ctx, used: new(atomic.Bool),
		dispatch: ports.WorkflowDispatch{InvocationId: id, Caller: caller, Request: request},
		target:   ports.UC01EarlyTarget{AttemptId: id, Revision: request.Revision, ScenarioId: request.ScenarioId},
	}, nil
}

func (i *EarlyIntent) Target() ports.UC01EarlyTarget    { return i.target }
func (i *EarlyIntent) Dispatch() ports.WorkflowDispatch { return i.dispatch }
