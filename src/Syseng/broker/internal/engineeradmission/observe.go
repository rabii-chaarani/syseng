package engineeradmission

import (
	"context"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Observe consumes the attempt even on refusal. Both cancellation scopes
// must remain live across the deployment authority read.
func (i *EarlyIntent) Observe(ctx context.Context, target ports.UC01EarlyTarget) bool {
	if i.used == nil || !i.used.CompareAndSwap(false, true) || target != i.Target() {
		return false
	}
	check, _ := i.live.Value(earlyPeerKey{}).(earlyPeerCheck)
	if check == nil || i.live.Err() != nil || ctx.Err() != nil {
		return false
	}
	live, cancel := context.WithCancel(i.live)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	return check(live, i.dispatch.Caller) && i.live.Err() == nil && ctx.Err() == nil
}
