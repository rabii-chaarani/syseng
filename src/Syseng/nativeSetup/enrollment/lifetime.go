//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
)

func (b *bound) current() bool {
	if b.key == nil || !b.live(b.roster) {
		return false
	}
	t := b.now()
	return t.Unix() >= b.roster.Start && t.Unix() < b.roster.End && t.Before(b.deadline)
}
func (b *bound) retire()          { clear(b.key); b.key = nil }
func (b *bound) public() [32]byte { return [32]byte(b.key[ed25519.SeedSize:]) }
func (b *bound) sign(c Challenge, p Proof, step byte) Signature {
	return Signature(ed25519.Sign(b.key, transcript(b.roster, c, p, step)))
}
