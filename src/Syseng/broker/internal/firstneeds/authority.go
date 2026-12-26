package firstneeds

import (
	"context"
	"database/sql"
)

func NewController(ctx context.Context, s InstallSpec, peers [2]Peer, control, journal *sql.DB) (*Controller, error) {
	return newController(ctx, s, peers, control, journal, nil)
}

func newController(ctx context.Context, s InstallSpec, peers [2]Peer, control, journal *sql.DB, acquire func(context.Context) (func(), error)) (*Controller, error) {
	s = s.Frozen()
	c := &Controller{spec: s, control: control, journal: journal, acquire: acquire}
	for n, p := range peers {
		channel, ok := p.(Endpoint)
		if !ok {
			return nil, ErrUnverified
		}
		c.peers[n] = channel
	}
	release, err := c.effect(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	if err := c.inspect(ctx, control); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Controller) Revoke(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n1Scoped(c.spec) {
		// A permanent root marker is already visible. Native endpoints must
		// retire even if the independent activation mirror cannot be written.
		defer func() {
			for _, peer := range c.peers {
				if conn, ok := peer.(interface{ Close() }); ok {
					conn.Close()
				}
			}
		}()
	}
	result, err := c.control.ExecContext(ctx, "UPDATE activation SET revoked=1 WHERE project=? AND manifest=?", c.spec.Caller.ProjectId, Digest(c.spec.Bytes()))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return ErrUnverified
	}
	if n1Scoped(c.spec) {
		return nil
	}
	return c.retireRoles(ctx)
}
