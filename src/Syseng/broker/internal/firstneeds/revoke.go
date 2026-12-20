package firstneeds

import (
	"context"
	"errors"
)

// Revocation in the controller is durable before notification. Failure to
// deliver a notification must never re-enable local authorization.
func (c *Controller) retireRoles(ctx context.Context) error {
	q := c.last
	q.Interview.Caller = c.spec.Caller
	q.Reference = Digest(c.spec.Bytes())
	q.Purpose = "revoke"
	_, a := c.prove(ctx, q, 0)
	_, b := c.prove(ctx, q, 1)
	return errors.Join(a, b)
}
