//go:build cgo

package firstneeds

import (
	"context"
)

func (m *MachEndpoint) Close() { m.mu.Lock(); defer m.mu.Unlock(); m.wire.close() }
func (m *MachEndpoint) Accept(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.accepted {
		m.wire.close()
		return ErrUnverified
	}
	hello, err := m.wire.receive(ctx, roleHello)
	if err != nil || len(hello) != 0 || m.wire.send(brokerHello, nil) != nil {
		m.wire.close()
		return ErrUnverified
	}
	m.accepted = true
	return nil
}

func (w *machWire) hello(ctx context.Context) error {
	if w.send(roleHello, nil) != nil {
		return ErrUnverified
	}
	if msg, err := w.receive(ctx, brokerHello); err != nil || len(msg) != 0 {
		return ErrUnverified
	}
	return nil
}
