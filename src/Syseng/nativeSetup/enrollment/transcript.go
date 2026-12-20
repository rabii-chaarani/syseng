//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
	"encoding/binary"
	"errors"
)

var ErrRefused = errors.New("enrollment refused")

type Signature [ed25519.SignatureSize]byte
type Challenge struct {
	Role   Role
	Public [ed25519.PublicKeySize]byte
	Nonce  [32]byte
}
type Proof struct {
	Public    [ed25519.PublicKeySize]byte
	Nonce     [32]byte
	Signature Signature
}

// Only this fixed disposable profile can be represented. No caller message
// or business request can be passed through the signing interface.
func transcript(roster Roster, c Challenge, p Proof, step byte) []byte {
	out := []byte("syseng/qualification/407/disposable/installer/v1\x00")
	out = append(out, step)
	digest := roster.Digest()
	out = append(out, digest[:]...)
	out, _ = binary.Append(out, binary.BigEndian, c)
	out = append(out, p.Public[:]...)
	return append(out, p.Nonce[:]...)
}

const (
	possession byte = iota + 1
	acceptance
	acknowledgment
)
