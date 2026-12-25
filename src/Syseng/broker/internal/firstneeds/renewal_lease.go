package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"time"
)

// Compete with revocation and the existing writer lease. An old controller
// keeps its prior identity, so it fails the next inspect or checkSpend.
func (c *Controller) Renew(ctx context.Context, root ed25519.PublicKey, r Renewal) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	r = r.Frozen()
	root = bytes.Clone(root)
	if !r.Authorized(root) || !bytes.Equal(c.spec.Bytes(), r.Prior.Bytes()) {
		return ErrUnverified
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	tx, err := c.control.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	release, err := c.effect(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err = c.verifyRenewal(ctx, tx, root, r); err != nil {
		return err
	}
	return c.transition(ctx, tx, r)
}

func (c *Controller) transition(ctx context.Context, tx *sql.Tx, r Renewal) error {
	var roles liveRoles
	fresh := Controller{spec: r.Next, peers: c.peers}
	if err := fresh.probeEnrollment(ctx, &roles); err != nil {
		return err
	}
	if err := pinRoles(ctx, tx, "INSERT INTO main.observed(id) VALUES(?),(?)", r.Next); err != nil {
		return err
	}
	if err := r.swap(ctx, tx); err != nil {
		return err
	}
	if err := fresh.probeEnrollment(ctx, &roles); err != nil {
		return err
	}
	return tx.Commit()
}
