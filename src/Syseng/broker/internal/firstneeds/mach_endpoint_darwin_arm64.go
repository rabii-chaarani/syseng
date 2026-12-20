//go:build cgo

package firstneeds

import (
	"crypto/ed25519"
	"crypto/rand"
	"sync"
)

// MachEndpoint is a single-use accepted session, never a reconnecting dialer.
type MachEndpoint struct {
	mu                               sync.Mutex
	wire                             *machWire
	role                             Role
	spec                             InstallSpec
	manifest, controller, connection string
	accepted                         bool
	pending                          *Request
}

func ListenMach(pin MachPin, root ed25519.PublicKey, s InstallSpec, sig []byte, index int) (*MachEndpoint, error) {
	s = s.Frozen()
	if index < 0 || index >= len(s.Roles) || s.Verify(root, sig) != nil || s.Roles[index].PID != int64(pin.PID) {
		return nil, ErrUnverified
	}
	role := s.Roles[index]
	w, err := openWire(pin, s.Installation, string(role.Channel), true)
	if err != nil {
		return nil, err
	}
	return &MachEndpoint{wire: w, role: role, spec: s, manifest: Digest(s.Bytes()), controller: Digest(root), connection: rand.Text()}, nil
}

// Check the signed scope before disclosing a challenge to a live peer.
func (m *MachEndpoint) matches(c Challenge) bool {
	return c.Channel == m.role.Channel && c.Manifest == m.manifest && c.Installation == m.spec.Installation
}
