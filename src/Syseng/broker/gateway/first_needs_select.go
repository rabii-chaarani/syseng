package gateway

import (
	"context"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func (r *firstRun) selectFirst(ctx context.Context, g FirstUseGrant) error {
	if g.Ordinary {
		return nil
	}
	key, err := r.lookup(ctx, g.State)
	if err != nil {
		return err
	}
	r.session = g.Session
	if key != nil {
		return r.selectRecovery(*key)
	}
	if err := r.Records.FirstNeedsReady(ctx, r.authority.attempt, g.State, first.Policy(r.checkPolicy)); err != nil {
		return err
	}
	r.selectFresh(g)
	return nil
}

func (r *firstRun) Current(ctx context.Context, k bc.UC01FirstNeedsEffectKey) (*bc.UC01FirstNeedsRead, *bc.UC01FirstNeedsReadback) {
	if r.original == nil || !reflect.DeepEqual(k, *r.original) {
		return nil, nil
	}
	r.original = nil
	return r.read(ctx, "current", freshFirstExchange(r.interview.Exchange.InvocationId), &k)
}
