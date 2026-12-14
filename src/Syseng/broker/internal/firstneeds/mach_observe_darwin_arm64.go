//go:build cgo

package firstneeds

import (
	"bytes"
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (m *MachEndpoint) Observe(ctx context.Context, r Role, q Request) (bc.UC01ManagedMessageEvidence, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	pending := m.pending
	m.pending = nil
	if pending == nil || *pending != q || ctx.Err() != nil || r.PID != m.role.PID || r.Channel != m.role.Channel || !bytes.Equal(r.Public, m.role.Public) || !m.wire.live() {
		if pending != nil {
			m.wire.close()
		}
		return bc.UC01ManagedMessageEvidence{}, ErrUnverified
	}
	image := brokerImage()
	if image == "" {
		m.wire.close()
		return bc.UC01ManagedMessageEvidence{}, ErrUnverified
	}
	return m.evidence(q, image), nil
}
