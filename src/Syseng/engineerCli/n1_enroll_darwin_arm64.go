//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"context"
	"crypto/ed25519"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

// EnrollN1 is separate from the argv-driven review commands. The dedicated
// engineer process calls it on the main thread with the installed lifetime.
func EnrollN1(ctx context.Context) ([32]byte, error) {
	return broker.RequestN1Enrollment(ctx, confirmN1Challenge)
}

func confirmN1Challenge(ctx context.Context, challenge [32]byte, current func() bool) (ed25519.PublicKey, []byte, error) {
	var key ed25519.PublicKey
	var proof []byte
	enrollment := &n1Enrollment{challenge: challenge, current: current, deliver: func(pub ed25519.PublicKey, sig []byte) error {
		key, proof = pub, sig
		return nil
	}}
	if err := requestN1Consent(ctx, enrollment); err != nil {
		return nil, nil, err
	}
	return key, proof, nil
}
