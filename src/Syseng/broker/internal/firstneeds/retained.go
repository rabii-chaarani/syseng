package firstneeds

import (
	"context"
)

func (c *Controller) retained(ctx context.Context) ([]byte, error) {
	var blob []byte
	s := c.spec
	err := c.journal.QueryRowContext(ctx, "SELECT retained FROM first_needs WHERE project=? AND proof=? AND generation=?", s.Caller.ProjectId, s.State.ProofID, s.State.ProofRevision).Scan(&blob)
	return blob, err
}
