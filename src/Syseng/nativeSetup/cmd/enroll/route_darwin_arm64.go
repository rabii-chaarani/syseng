//go:build syseng_enrollment && cgo

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"net"
	"time"
)

type route struct {
	role         launchRole
	conn         net.Conn
	deadline     time.Time
	identity     func() bool
	name, roster [32]byte
}
type hello struct {
	Version                 byte
	Lane                    launchRole
	Address, Context, Nonce [32]byte
}

func response(h hello, direction byte) [32]byte {
	data, err := binary.Append(append([]byte("syseng/route/v1"), direction), binary.BigEndian, h)
	if err != nil {
		panic("invalid route message layout")
	}
	return sha256.Sum256(data)
}
func (r route) valid() bool {
	return r.conn != nil && r.identity != nil && r.name != [32]byte{} && r.roster != [32]byte{} && time.Now().Before(r.deadline) && r.identity()
}
