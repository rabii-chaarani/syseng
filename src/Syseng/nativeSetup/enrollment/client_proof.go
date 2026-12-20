//go:build syseng_enrollment

package enrollment

import (
	"encoding/binary"
	"net"
)

func (p *Participant) exchangeProof(conn net.Conn, verify func() bool) error {
	// Read the fixed challenge before querying the accepted socket's owner.
	// Never respond until that owner has been authenticated.
	var ch Challenge
	if binary.Read(conn, binary.BigEndian, &ch) != nil || !verify() {
		return ErrRefused
	}
	proof, err := p.Respond(ch)
	if err != nil {
		return err
	}
	if !verify() || binary.Write(conn, binary.BigEndian, proof) != nil {
		return ErrRefused
	}
	var receipt Signature
	if binary.Read(conn, binary.BigEndian, &receipt) != nil || !verify() {
		return ErrRefused
	}
	return p.sendAck(conn, receipt, verify)
}
