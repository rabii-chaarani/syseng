//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"

	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// Only the protected controller has the one-use installer permit. Readback
// uses an independent current receipt and cannot initiate enrollment.
type n1Controller struct {
	engineer [32]byte
	permit   *pr.N1Commission
	read     func(context.Context) ([32]byte, error)
	publish  func(context.Context, pr.N1Candidate, func() bool) error
}

func (c *n1Controller) handle(w *n1Wire) error {
	kind, _, err := w.receive()
	if err != nil || !w.idle() {
		return errN1Link
	}
	switch kind {
	case n1Status:
		return c.reply(w, "")
	case n1Enroll:
		if c.publish == nil || c.read == nil {
			return errN1Link
		}
		p, err := c.permit.Begin(w.ctx, w.idle)
		if err != nil {
			return errN1Link
		}
		return c.enroll(w, p)
	}
	return errN1Link
}

func (c *n1Controller) enroll(w *n1Wire, p *pr.N1Pending) error {
	challenge := p.Challenge()
	if !p.Current() || w.send(n1Challenge, challenge[:]) != nil {
		return errN1Link
	}
	data, err := w.expect(n1Proof)
	if err != nil || !w.idle() {
		return errN1Link
	}
	candidate, err := p.Candidate(data[:ed25519.PublicKeySize], data[ed25519.PublicKeySize:])
	if err != nil || !p.Current() {
		return errN1Link
	}
	// A lost acknowledgement is reconciled by read-only status. Never reissue.
	if c.publish(w.ctx, candidate, p.Current) != nil {
		return errN1Link
	}
	return c.reply(w, candidate.Anchor.TransitionDigest)
}

func (c *n1Controller) reply(w *n1Wire, expected string) error {
	if c.read == nil {
		return w.send(n1Unavailable, nil)
	}
	receipt, err := c.read(w.ctx)
	if err != nil || receipt == [32]byte{} || (expected != "" && hex.EncodeToString(receipt[:]) != expected) {
		return w.send(n1Unavailable, nil)
	}
	if w.send(n1Receipt, receipt[:]) != nil {
		return errN1Link
	}
	_, err = w.expect(n1Received)
	return err
}
