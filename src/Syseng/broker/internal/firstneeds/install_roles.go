package firstneeds

import (
	"bytes"
	"crypto/ed25519"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (s InstallSpec) validRoles(key ed25519.PublicKey) bool {
	channels := [2]bc.UC01ManagedChannel{bc.UC01ManagedChannelAgentDispatch, bc.UC01ManagedChannelHostObservation}
	for n, r := range s.Roles {
		if r.Channel != channels[n] || r.PID <= 0 || len(r.Public) != ed25519.PublicKeySize || bytes.Equal(r.Public, key) {
			return false
		}
	}
	a, b := s.Roles[0], s.Roles[1]
	return a.PID != b.PID && !bytes.Equal(a.Public, b.Public)
}

// Frozen prevents an installer-side slice alias from changing a verified key.
func (s InstallSpec) Frozen() InstallSpec {
	for i := range s.Roles {
		s.Roles[i].Public = bytes.Clone(s.Roles[i].Public)
	}
	return s
}
