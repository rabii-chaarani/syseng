package gateway

import (
	"context"
	"errors"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (publication *SourcePublication) publishNative(ctx context.Context, staged *brokercontracts.StagedWorkflowResult, policy CurrentSourcePolicy, write func(context.Context, []byte) (SourceWriteDisposition, error)) (string, error) {
	authority, err := publication.consume()
	if err != nil {
		return "", err
	}
	evidence := SourcePublicationEvidence{AdmittedRevision: authority.revision}
	defer authority.evidence.Store(&evidence)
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
	payload, err := publication.check(authority.invocationID, staged)
	if err != nil {
		return "", err
	}
	if payload == nil {
		return "independent denial", nil
	}
	return authority.publishWithinPolicy(ctx, policy, payload, write, &evidence)
}
