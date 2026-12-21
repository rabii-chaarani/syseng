package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const sourceEffectProduced = "effect produced"

func (authority *sourcePublicationAuthority) publishWithinPolicy(ctx context.Context, policy CurrentSourcePolicy, payload []byte, write func(context.Context, []byte) (SourceWriteDisposition, error), evidence *SourcePublicationEvidence) (string, error) {
	return authority.withCurrentPolicy(ctx, policy, func(fence context.Context, current brokercontracts.StoredAttemptPolicy) (string, error) {
		return authority.writeUnderCurrentPolicy(ctx, fence, current, payload, write, evidence)
	})
}

func (authority *sourcePublicationAuthority) withCurrentPolicy(ctx context.Context, policy CurrentSourcePolicy, use func(context.Context, brokercontracts.StoredAttemptPolicy) (string, error)) (string, error) {
	var outcome string
	var evaluated bool
	found, err := policy.WithCurrentPolicy(ctx, copiedAttempt(authority.attempt), func(fence context.Context, current brokercontracts.StoredAttemptPolicy) error {
		if evaluated {
			return errors.New("current policy evaluated source publication twice")
		}
		evaluated = true
		var err error
		outcome, err = use(fence, current)
		return err
	})
	if err != nil {
		return outcome, err
	}
	if found != evaluated {
		return outcome, errors.New("source policy lookup and evaluation disagree")
	}
	if !found {
		return checkSourcePublication(ctx, authority.passed, observedConditions(authority.attempt))
	}
	return outcome, nil
}

func (publication *SourcePublication) consume() (*sourcePublicationAuthority, error) {
	if publication == nil || publication.authority == nil || !publication.authority.used.CompareAndSwap(false, true) {
		return nil, errors.New("source publication is unavailable or already consumed")
	}
	return publication.authority, nil
}
