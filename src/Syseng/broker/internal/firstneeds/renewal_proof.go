package firstneeds

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type liveRoles [2]bc.UC01ManagedChannelEnrollment

func (c *Controller) probeEnrollment(ctx context.Context, prior *liveRoles) error {
	q := renewalProbe(c.spec.Caller, Digest(c.spec.Bytes()))
	for n := range c.peers {
		m, err := c.prove(ctx, q, n)
		if err != nil {
			return err
		}
		if prior[n].ConnectionIdentity != "" && prior[n] != m.Enrollment {
			return ErrUnverified
		}
		if m.Enrollment.ConnectionIdentity == "" {
			return ErrUnverified
		}
		prior[n] = m.Enrollment
	}
	return ctx.Err()
}
