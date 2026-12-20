//go:build syseng_enrollment

package enrollment

import (
	"encoding/binary"
	"io"
	"net"
)

func (p *Participant) sendAck(conn net.Conn, receipt Signature, verify func() bool) error {
	ack, err := p.Acknowledge(receipt)
	if err != nil {
		return err
	}
	if !verify() {
		return ErrRefused
	}
	if err = binary.Write(conn, binary.BigEndian, ack); err != nil {
		return err
	}
	// Keep the Unix endpoint open through the controller's final token check.
	if writer, ok := conn.(interface{ CloseWrite() error }); ok {
		if writer.CloseWrite() != nil {
			return ErrRefused
		}
		var extra [1]byte
		if n, err := conn.Read(extra[:]); n != 0 || err != io.EOF {
			return ErrRefused
		}
	}
	return nil
}
