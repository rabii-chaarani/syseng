//go:build cgo

package firstneeds

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
)

func (m *MachEndpoint) Respond(ctx context.Context, c Challenge) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.accepted || m.pending != nil || ctx.Err() != nil || !m.matches(c) {
		m.wire.close()
		return nil, ErrUnverified
	}
	data, err := json.Marshal(c)
	if err != nil || m.wire.send(brokerChallenge, data) != nil {
		m.wire.close()
		return nil, ErrUnverified
	}
	sig, err := m.wire.receive(ctx, roleSignature)
	if err != nil || !ed25519.Verify(m.role.Public, c.Bytes(), sig) {
		m.wire.close()
		return nil, ErrUnverified
	}
	m.pending = &c.Request
	return sig, nil
}
