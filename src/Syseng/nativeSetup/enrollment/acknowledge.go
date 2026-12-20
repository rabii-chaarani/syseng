//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
)

func (p *Participant) Acknowledge(receipt Signature) (Signature, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b := p.binding
	defer b.retire()
	if !b.current() || p.challenge.Role != p.role {
		return Signature{}, ErrRefused
	}
	msg := transcript(b.roster, p.challenge, p.proof, acceptance)
	if !ed25519.Verify(p.challenge.Public[:], msg, receipt[:]) || !b.current() {
		return Signature{}, ErrRefused
	}
	p.receipt = receipt
	ack := transcript(b.roster, p.challenge, p.proof, acknowledgment)
	p.ack = Signature(ed25519.Sign(b.key, append(ack, receipt[:]...)))
	return p.ack, nil
}
