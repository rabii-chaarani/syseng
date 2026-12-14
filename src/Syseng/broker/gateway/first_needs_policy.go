package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (r *firstRun) checkPolicy(ctx context.Context, p bc.StoredAttemptPolicy) error {
	a := r.authority
	if p.PolicyRevision != a.revision || a.used.Load() || a.lifetime.Err() != nil {
		return errFirstUse
	}
	decision, err := a.checkCurrentPublication(ctx, p)
	if err != nil || decision != sourceEffectProduced {
		return errFirstUse
	}
	return nil
}
