//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"context"
	"crypto/ed25519"

	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync/atomic"
)

const n1PatchHash = "3208e7e94605be9368e612c06e6e8d28091195b2cf635a938158fcc3efb2b43f"

var errN1Unavailable = errors.New("private Needs enrollment unavailable")

// Only the authenticated enrollment connection may construct this handoff.
// Its lifetime context must end at disconnect, cancellation or expiry.
type n1Enrollment struct {
	challenge [32]byte
	current   func() bool
	deliver   func(ed25519.PublicKey, []byte) error
	used      atomic.Bool
}

func (s *n1Enrollment) live(ctx context.Context) bool {
	return ctx.Err() == nil && s.current() && ctx.Err() == nil
}

func (s *n1Enrollment) confirm(ctx context.Context, patch []byte, prompt func(context.Context, []byte) bool) error {
	if s.used.Swap(true) || s.challenge == [32]byte{} || s.current == nil || s.deliver == nil || prompt == nil {
		return errN1Unavailable
	}
	digest := sha256.Sum256(patch)
	if hex.EncodeToString(digest[:]) != n1PatchHash || !s.live(ctx) || !prompt(ctx, patch) || !s.live(ctx) {
		return errN1Unavailable
	}
	return s.signAndDeliver(ctx)
}
