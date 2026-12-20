//go:build syseng_enrollment

package enrollment

import "crypto/sha256"

// Observation is a digest-only diagnostic. It never substitutes for
// independent process identity or the installer's closure inspection.
type Observation struct {
	Controller, Key, Receipt, Ack [32]byte
}

func (c *Controller) Observation(role Role) (Observation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !role.peer() || !c.valid() || c.grants[role].state != closed {
		return Observation{}, ErrRefused
	}
	g := c.grants[role]
	return Observation{sha256.Sum256(g.challenge.Public[:]), sha256.Sum256(g.proof.Public[:]), sha256.Sum256(g.receipt[:]), sha256.Sum256(g.ack[:])}, nil
}

func (p *Participant) Observation() (Observation, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.receipt == (Signature{}) {
		return Observation{}, ErrRefused
	}
	return Observation{sha256.Sum256(p.challenge.Public[:]), sha256.Sum256(p.proof.Public[:]), sha256.Sum256(p.receipt[:]), sha256.Sum256(p.ack[:])}, nil
}
