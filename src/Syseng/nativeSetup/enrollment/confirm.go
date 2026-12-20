//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
)

func (c *Controller) Confirm(role Role, ack Signature) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !role.peer() || !c.valid() {
		return ErrRefused
	}
	g := &c.grants[role]
	if g.state != consumed {
		return ErrRefused
	}
	msg := transcript(c.binding.roster, g.challenge, g.proof, acknowledgment)
	msg = append(msg, g.receipt[:]...)
	if !ed25519.Verify(g.proof.Public[:], msg, ack[:]) || !c.valid() {
		c.binding.retire()
		return ErrRefused
	}
	g.ack = ack
	g.state = confirmed
	return nil
}
