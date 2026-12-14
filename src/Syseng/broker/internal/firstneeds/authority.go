package firstneeds

import (
	"context"
	"database/sql"
)

func NewController(ctx context.Context, s InstallSpec, peers [2]Peer, control, journal *sql.DB) (*Controller, error) {
	s = s.Frozen()
	c := &Controller{spec: s, control: control, journal: journal}
	for n, p := range peers {
		channel, ok := p.(Endpoint)
		if !ok {
			return nil, ErrUnverified
		}
		c.peers[n] = channel
	}
	if err := c.inspect(ctx, control); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Controller) Revoke(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	result, err := c.control.ExecContext(ctx, "UPDATE activation SET revoked=1 WHERE project=? AND manifest=?", c.spec.Caller.ProjectId, Digest(c.spec.Bytes()))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return ErrUnverified
	}
	return c.retireRoles(ctx)
}
