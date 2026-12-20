//go:build syseng_enrollment

package enrollment

import (
	"crypto/ed25519"
	"sync"
	"time"
)

type Participant struct {
	mu        sync.Mutex
	binding   *bound
	role      Role
	challenge Challenge
	proof     Proof
	receipt   Signature
	ack       Signature
}

func NewParticipant(r Roster, role Role, k ed25519.PrivateKey, now func() time.Time, live func(Roster) bool) *Participant {
	if !role.peer() {
		return nil
	}
	b := bind(r, k, now, live)
	if b == nil {
		return nil
	}
	return &Participant{binding: b, role: role}
}
