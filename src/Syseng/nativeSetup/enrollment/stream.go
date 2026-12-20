//go:build syseng_enrollment

package enrollment

import (
	"net"
	"time"
)

// Exchange takes ownership of the single accepted connection. The caller
// obtains role and verify from the installer, never from the wire.
func (c *Controller) Exchange(conn net.Conn, role Role, deadline time.Time, verify func() bool) (err error) {
	if conn == nil {
		c.Retire()
		return ErrRefused
	}
	defer func() {
		if err != nil {
			conn.Close()
			c.Retire()
		}
	}()
	if deadline.IsZero() || conn.SetDeadline(deadline) != nil || verify == nil || !verify() {
		return ErrRefused
	}
	return c.exchangeProof(conn, role, verify)
}
