//go:build syseng_enrollment && cgo

package main

import (
	"encoding/binary"
)

func (r route) roundTrip(h hello, step byte) bool {
	if binary.Write(r.conn, binary.BigEndian, response(h, step)) != nil {
		return false
	}
	var reply [32]byte
	return binary.Read(r.conn, binary.BigEndian, &reply) == nil && reply == response(h, step+1) && r.valid()
}
