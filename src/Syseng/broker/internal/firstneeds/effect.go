package firstneeds

import "context"

// Called only under the owner's transaction or during checked activation.
// The activation check and its synchronous consumer share this same lease.
func (c *Controller) effect(ctx context.Context) (func(), error) {
	if c.acquire == nil {
		if n1Scoped(c.spec) {
			return nil, ErrUnverified
		}
		return func() {}, nil
	}
	release, err := c.acquire(ctx)
	if err != nil || release == nil {
		return nil, ErrUnverified
	}
	if ctx.Err() != nil {
		release()
		return nil, ctx.Err()
	}
	return release, nil
}
