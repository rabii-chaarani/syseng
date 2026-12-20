package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// The lookup always comes from the broker's retained history. A Records
// echo cannot establish a reference or open a new exchange.
func (r *firstRun) resolveRead(ctx context.Context, g FirstUseGrant) (*bc.UC01FirstNeedsEffectKey, error) {
	k, err := r.lookup(ctx, g.State)
	if err != nil || k == nil || k.EffectId != r.reference || g.Ordinary || !continuousSession(r.session, g.Session) {
		return nil, errFirstUse
	}
	if g.Request.Purpose == "recover" && k.Exchange.InvocationId == g.Request.Exchange.InvocationId {
		return nil, errFirstUse
	}
	return k, nil
}
