package gateway

import (
	"context"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func (r *firstRun) read(ctx context.Context, purpose string, x bc.EvidenceExchange, expected *bc.UC01FirstNeedsEffectKey) (*bc.UC01FirstNeedsRead, *bc.UC01FirstNeedsReadback) {
	var read *bc.UC01FirstNeedsRead
	var observed *bc.UC01FirstNeedsReadback
	err := r.verified(ctx, purpose, x, func(g FirstUseGrant) error {
		k, err := r.resolveRead(ctx, g)
		if err != nil {
			return errFirstUse
		}
		if expected != nil && !reflect.DeepEqual(*expected, *k) {
			return errFirstUse
		}

		read = &bc.UC01FirstNeedsRead{Key: *k, Exchange: x}
		observed, err = r.Records.ReadFirstNeeds(ctx, r.authority.attempt, g.State, *read, first.Policy(r.checkPolicy))
		return err
	})
	if err != nil {
		return nil, nil
	}
	return read, observed
}
