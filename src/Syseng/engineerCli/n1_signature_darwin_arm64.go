//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func (s *n1Enrollment) signAndDeliver(ctx context.Context) error {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return errN1Unavailable
	}
	defer clear(private)
	msg, err := broker.N1PolicyMessage(s.challenge, public)
	if err != nil || !s.live(ctx) {
		return errN1Unavailable
	}
	sig := ed25519.Sign(private, msg)
	clear(private)
	if !s.live(ctx) || s.deliver(public, sig) != nil || ctx.Err() != nil {
		return errN1Unavailable
	}
	return nil
}
