package firstneeds

import (
	"context"
	"errors"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func Policy(f func(context.Context, bc.StoredAttemptPolicy) error) Check {
	return Check{use: f, spent: new(atomic.Bool)}
}
func (c Check) Evaluate(ctx context.Context, p bc.StoredAttemptPolicy) error {
	if c.use == nil || !c.spent.CompareAndSwap(false, true) {
		return errors.New("first use requires a live policy check")
	}
	return c.use(ctx, p)
}
