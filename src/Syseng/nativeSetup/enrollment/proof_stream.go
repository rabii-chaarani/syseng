//go:build syseng_enrollment

package enrollment

import (
	"encoding/binary"
	"net"
)

func (c *Controller) exchangeProof(conn net.Conn, role Role, verify func() bool) error {
	ch, err := c.Begin(role)
	if err != nil {
		return err
	}
	if err = binary.Write(conn, binary.BigEndian, ch); err != nil {
		return err
	}
	var p Proof
	if binary.Read(conn, binary.BigEndian, &p) != nil || !verify() {
		return ErrRefused
	}
	receipt, err := c.Consume(role, p)
	if err != nil {
		return err
	}
	if !verify() || binary.Write(conn, binary.BigEndian, receipt) != nil {
		return ErrRefused
	}
	return c.readAck(conn, role, verify)
}
