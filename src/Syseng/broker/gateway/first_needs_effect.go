package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func (r *firstRun) forward(ctx context.Context, g FirstUseGrant, key bc.UC01FirstNeedsEffectKey, obs *owner.FirstNeedsWriterObservation) error {
	r.session = g.Session
	create := bc.UC01FirstNeedsCreate{Admission: bc.UC01FirstNeedsWriterAdmission{Key: key, ManagedSession: g.Session, WorkerObservation: g.Worker, ExpectedFirstStateVersion: g.State.Version}}
	reserve := first.BeforeEntry(func() error {
		if ctx.Err() != nil || r.authority.lifetime.Err() != nil || r.authority.used.Load() {
			return errFirstUse
		}
		if err := g.Reserve(key, func() error { return r.reserve(ctx, key) }); err != nil {
			return err
		}
		obs.SuppressedBeforeForwarding = false
		obs.OriginalKey = &key
		r.original = &key
		return nil
	})
	receipt, err := r.Records.CreateFirstNeeds(ctx, r.authority.attempt, g.State, create, first.Policy(r.checkPolicy), reserve)
	obs.Settlement = receipt
	return err
}
