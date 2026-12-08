package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CurrentSourcePolicy runs use synchronously while the authoritative record is fenced.
type CurrentSourcePolicy interface {
	WithCurrentPolicy(ctx context.Context, attempt contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error)
}

// Publish consumes the admission and invokes write under a current policy fence.
func (publication *SourcePublication) Publish(ctx context.Context, staged *brokercontracts.StagedWorkflowResult, policy CurrentSourcePolicy, write func(context.Context, []byte) error) (string, error) {
	authority, err := publication.consume()
	if err != nil {
		return "", err
	}
	if ctx == nil || policy == nil || write == nil {
		return "", errors.New("source publication requires a context, current policy, and writer")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(authority.lifetime, cancel)
	defer stop()
	if err := errors.Join(ctx.Err(), authority.lifetime.Err()); err != nil {
		return "", err
	}
	payload, err := checkedSourcePayload(authority.invocationID, staged)
	if err != nil {
		return "", err
	}
	if payload == nil {
		return "independent denial", nil
	}
	return authority.publishWithinPolicy(ctx, policy, payload, write)
}
