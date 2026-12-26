package firstneeds

import (
	"context"
	"database/sql"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Hold an immediate controller transaction against revocation. A create
// spends its independent grant only at the Records writer boundary, after
// the policy and first-state comparisons have both succeeded.
func (c *Controller) withLease(ctx context.Context, q Request, g Grant, use func(Grant) error) error {
	if q.Purpose == "inspect" || q.Purpose == "review" {
		tx, end, err := BeginReadFence(ctx, c.control)
		if err != nil {
			return err
		}
		defer end()
		defer tx.Rollback()
		release, err := c.effect(ctx)
		if err != nil {
			return err
		}
		defer release()
		if err = c.inspect(ctx, tx); err != nil {
			return err
		}
		return use(g)
	}
	tx, err := c.control.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer endLease(&tx)
	release, err := c.effect(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if release != nil {
			release()
		}
	}()
	if err = c.inspect(ctx, tx); err != nil {
		return err
	}
	if q.Purpose == "create" {
		g.beforeEntry = func(k bc.UC01FirstNeedsEffectKey) error {
			if err := c.confirmReservation(ctx, q, g, k); err != nil {
				return err
			}
			if err := c.spend(ctx, tx, q, k); err != nil {
				return err
			}
			release()
			release = nil
			// Reacquire and recheck after the independent durable commit. A
			// revocation in this gap must suppress the Records writer.
			tx, err = c.control.BeginTx(ctx, nil)
			if err != nil {
				return err
			}
			release, err = c.effect(ctx)
			if err != nil {
				return err
			}
			return c.checkSpend(ctx, tx, q, k)
		}
	}
	return use(g)
}

// The transaction can be replaced after a durable spend.
func endLease(tx **sql.Tx) {
	if *tx != nil {
		(*tx).Rollback()
	}
}

// WithActive serializes engineer settlement with revocation and renewal.
// Agent submissions still require WithVerified and both live role proofs.
func (c *Controller) WithActive(ctx context.Context, use func() error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.withLease(ctx, Request{Purpose: "review"}, Grant{}, func(Grant) error { return use() })
}
