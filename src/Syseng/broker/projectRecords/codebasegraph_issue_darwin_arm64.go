//go:build syseng_codebasegraph

package projectRecords

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"sync/atomic"
)

// N1Commission lives only in the protected controller. Its zero value
// cannot issue anything. A copied handle shares the same consumption bit.
type N1Commission struct {
	used      *atomic.Bool
	root      ed25519.PublicKey
	signer    crypto.Signer
	inventory []byte
	current   func() bool
	link      *n1LiveCommission
}

type N1Pending struct {
	used      *atomic.Bool
	issuer    *N1Commission
	challenge [32]byte
	live      func() bool
}

// Begin reserves the entire exchange, including failed and abandoned attempts.
// Neither a caller-provided challenge nor a retained bundle can start it.
func (c *N1Commission) Begin(ctx context.Context, peer func() bool) (*N1Pending, error) {
	if c == nil || c.used == nil || c.used.Swap(true) || c.current == nil || peer == nil || ctx == nil {
		return nil, errDraftDenied
	}
	live := func() bool { return ctx.Err() == nil && c.current() && peer() && ctx.Err() == nil }
	if !live() || c.signer == nil || draftDigest(c.inventory) != pilotInventory {
		return nil, errDraftDenied
	}
	key, ok := c.signer.Public().(ed25519.PublicKey)
	if !ok || len(key) != ed25519.PublicKeySize || !bytes.Equal(key, c.root) {
		return nil, errDraftDenied
	}
	p := &N1Pending{used: new(atomic.Bool), issuer: c, live: live}
	if _, err := rand.Read(p.challenge[:]); err != nil || p.challenge == [32]byte{} || !live() {
		return nil, errDraftDenied
	}
	if c.link != nil && !c.link.announce(p.challenge) {
		return nil, errDraftDenied
	}
	return p, nil
}

// Current binds every release to both the exact peer and the installer's
// continuing authority. Consuming a proof never substitutes for this check.
func (p *N1Pending) Current() bool { return p != nil && p.live != nil && p.live() }

func (p *N1Pending) Challenge() [32]byte { return p.challenge }

// Candidate returns a verified public candidate only. Publication and its
// independent current receipt belong to the protected installer.
func (p *N1Pending) Candidate(key ed25519.PublicKey, proof []byte) (N1Candidate, error) {
	if p == nil || p.used == nil || p.used.Swap(true) || !p.live() || bytes.Equal(key, p.issuer.root) {
		return N1Candidate{}, errDraftDenied
	}
	c := CodebaseGraphConsent{Challenge: p.challenge, EngineerKey: bytes.Clone(key)}
	signature := bytes.Clone(proof)
	if c.VerifyPolicy(signature) != nil {
		return N1Candidate{}, errDraftDenied
	}
	result, err := p.build(c, signature)
	if err != nil || c.VerifyPackage(result.Anchor, result.Package, p.issuer.inventory) != nil || !p.live() {
		return N1Candidate{}, errDraftDenied
	}
	return result, nil
}
