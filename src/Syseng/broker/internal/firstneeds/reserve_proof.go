package firstneeds

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Both original roles corroborate the same full key at the actual
// reservation boundary. A missing or ambiguous response bars forwarding.
func (c *Controller) confirmReservation(ctx context.Context, q Request, g Grant, key bc.UC01FirstNeedsEffectKey) error {
	q.Purpose = "reserve"
	q.Reference = keyDigest(key)
	for n, prior := range []bc.UC01ManagedMessageEvidence{g.Session.Dispatch, g.Session.Observation} {
		peer, err := c.prove(ctx, q, n)
		if err != nil || peer.Enrollment != prior.Enrollment || peer.LaunchProof.Enrollment != prior.LaunchProof.Enrollment {
			return ErrUnverified
		}
	}
	return ctx.Err()
}

func (g Grant) Reserve(k bc.UC01FirstNeedsEffectKey, standalone func() error) error {
	if g.beforeEntry == nil {
		return standalone()
	}
	return g.beforeEntry(k)
}
