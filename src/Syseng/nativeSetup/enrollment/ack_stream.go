//go:build syseng_enrollment

package enrollment

import (
	"encoding/binary"
	"io"
	"net"
)

func (c *Controller) readAck(conn net.Conn, role Role, verify func() bool) error {
	var ack Signature
	if binary.Read(conn, binary.BigEndian, &ack) != nil || !verify() {
		return ErrRefused
	}
	if err := c.Confirm(role, ack); err != nil {
		return err
	}
	var extra [1]byte
	n, readErr := conn.Read(extra[:])
	if n != 0 || readErr != io.EOF || !verify() || conn.Close() != nil {
		return ErrRefused
	}
	return c.Closed(role)
}
