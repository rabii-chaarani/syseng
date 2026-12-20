//go:build syseng_enrollment && cgo

package main

import (
	"crypto/rand"
	"encoding/binary"
)

func (r route) verify() (hello, error) {
	h := hello{Version: 1, Lane: r.role, Address: r.name, Context: r.roster}
	rand.Read(h.Nonce[:])
	if !r.valid() || r.conn.SetDeadline(r.deadline) != nil || binary.Write(r.conn, binary.BigEndian, h) != nil {
		return h, errRefused
	}
	var answer [32]byte
	if binary.Read(r.conn, binary.BigEndian, &answer) != nil || answer != response(h, 1) || !r.valid() {
		return h, errRefused
	}
	return h, nil
}
