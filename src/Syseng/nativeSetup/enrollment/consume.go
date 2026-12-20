//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
)

func (c *Controller) Consume(role Role, p Proof) (Signature, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !role.peer() || !c.valid() {
		return Signature{}, ErrRefused
	}
	g := &c.grants[role]
	if g.state != offered || !c.distinct(p.Public) || p.Nonce == g.challenge.Nonce || p.Nonce == [32]byte{} {
		return Signature{}, ErrRefused
	}
	msg := transcript(c.binding.roster, g.challenge, p, possession)
	if !ed25519.Verify(p.Public[:], msg, p.Signature[:]) || !c.valid() {
		return Signature{}, ErrRefused
	}
	// A lost response or acknowledgment can never make this grant fresh again.
	g.proof = p
	g.state = consumed
	g.receipt = c.binding.sign(g.challenge, p, acceptance)
	return g.receipt, nil
}
