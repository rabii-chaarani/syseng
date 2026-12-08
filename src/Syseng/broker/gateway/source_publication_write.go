package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (authority *sourcePublicationAuthority) writeUnderCurrentPolicy(ctx, fence context.Context, current brokercontracts.StoredAttemptPolicy, payload []byte, write func(context.Context, []byte) error) (string, error) {
	if err := errors.Join(ctx.Err(), fence.Err(), authority.lifetime.Err()); err != nil {
		return "", err
	}
	outcome, err := authority.checkCurrentPublication(fence, current)
	if err != nil || outcome != sourceEffectProduced {
		return outcome, err
	}
	if err := errors.Join(ctx.Err(), fence.Err(), authority.lifetime.Err()); err != nil {
		return "", err
	}
	if err := write(fence, payload); err != nil {
		return "", err
	}
	return sourceEffectProduced, nil
}
