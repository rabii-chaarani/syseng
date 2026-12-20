//go:build syseng_enrollment

package enrollment

import (
	"crypto/rand"
)

func (p *Participant) Respond(ch Challenge) (Proof, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b := p.binding
	if !b.current() || p.challenge.Role != 0 || ch.Role != p.role || ch.Nonce == [32]byte{} || ch.Public == [32]byte{} || ch.Public == b.public() {
		b.retire()
		return Proof{}, ErrRefused
	}
	p.challenge = ch
	p.proof.Public = b.public()
	rand.Read(p.proof.Nonce[:])
	if p.proof.Nonce == ch.Nonce || p.proof.Nonce == [32]byte{} {
		b.retire()
		return Proof{}, ErrRefused
	}
	p.proof.Signature = b.sign(ch, p.proof, possession)
	return p.proof, nil
}
