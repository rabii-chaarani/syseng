package gateway

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func (a *sourcePublicationAuthority) checkDraftSetup(ctx context.Context, policy CurrentSourcePolicy, check func() first.Check) error {
	// The owner can lack an installed anchor before DraftHead can be entered.
	// Establish current authority even in that case, outside the reply fence.
	outcome, err := a.withCurrentPolicy(ctx, policy, func(fence context.Context, current bc.StoredAttemptPolicy) (string, error) {
		if err := check().Evaluate(fence, current); err != nil {
			return "", err
		}
		return sourceEffectProduced, nil
	})
	if err != nil || outcome != sourceEffectProduced {
		return errNativeDraft
	}

	return nil
}

func (p *SourcePublication) canPrepareDraft(ctx context.Context, policy CurrentSourcePolicy) bool {
	return p != nil && p.authority != nil && policy != nil && ctx != nil && ctx.Err() == nil
}
