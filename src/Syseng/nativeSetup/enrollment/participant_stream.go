//go:build syseng_enrollment

package enrollment

import (
	"net"
	"time"
)

func (p *Participant) Exchange(conn net.Conn, deadline time.Time, verify func() bool) (err error) {
	defer func() {
		p.mu.Lock()
		p.binding.retire()
		p.mu.Unlock()
		if conn != nil && conn.Close() != nil {
			err = ErrRefused
		}
	}()
	if conn == nil || deadline.IsZero() || conn.SetDeadline(deadline) != nil || verify == nil {
		return ErrRefused
	}
	return p.exchangeProof(conn, verify)
}
