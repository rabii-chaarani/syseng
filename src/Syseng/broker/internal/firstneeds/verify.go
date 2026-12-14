package firstneeds

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (c *Controller) WithVerified(ctx context.Context, q Request, use func(Grant) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if q.Interview.Caller != c.spec.Caller || ctx.Err() != nil || use == nil {
		return ErrUnverified
	}
	if err := c.inspect(ctx, c.control); err != nil {
		return err
	}
	session := bc.UC01ManagedFirstNeedsSession{Exchange: q.Exchange}
	var err error
	session.Dispatch, err = c.prove(ctx, q, 0)
	if err != nil {
		return err
	}
	session.Observation, err = c.prove(ctx, q, 1)
	if err != nil {
		return err
	}
	if err = c.consume(ctx, q); err != nil {
		return err
	}
	return c.withLease(ctx, q, Grant{Request: q, State: c.spec.State, Session: session}, use)
}
