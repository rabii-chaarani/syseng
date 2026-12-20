//go:build syseng_enrollment && cgo

package main

import (
	"encoding/binary"
)

func (r route) join() error {
	if r.conn == nil || r.conn.SetDeadline(r.deadline) != nil {
		return errRefused
	}
	var h hello
	if binary.Read(r.conn, binary.BigEndian, &h) != nil || !r.valid() || !r.accepts(h) {
		return errRefused
	}
	for step := byte(1); step <= 3; step += 2 {
		if !r.roundTrip(h, step) {
			return errRefused
		}
	}
	return nil
}
