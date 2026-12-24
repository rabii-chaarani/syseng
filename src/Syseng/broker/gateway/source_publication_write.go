package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (authority *sourcePublicationAuthority) writeUnderCurrentPolicy(ctx, fence context.Context, current brokercontracts.StoredAttemptPolicy, payload []byte, write func(context.Context, []byte) (SourceWriteDisposition, error), evidence *SourcePublicationEvidence) (string, error) {
	if matchesAttemptPolicy(current, authority.attempt) {
		evidence.CurrentRevision = current.PolicyRevision
	}
	if err := errors.Join(ctx.Err(), fence.Err(), authority.lifetime.Err()); err != nil {
		return "", err
	}
	if authority.draft && current.PolicyRevision != authority.revision {
		return "stale pass", nil
	}
	outcome, err := authority.checkCurrentPublication(fence, current)
	if err != nil || outcome != sourceEffectProduced {
		return outcome, err
	}
	if err := errors.Join(ctx.Err(), fence.Err(), authority.lifetime.Err()); err != nil {
		return "", err
	}
	disposition, err := write(fence, payload)
	evidence.Write = disposition
	if err != nil {
		return "", err
	}
	if !disposition.complete() {
		return "", errors.New("protected source writer did not confirm its complete write")
	}
	return sourceEffectProduced, nil
}
