//go:build syseng_enrollment && cgo

package main

import (
	"io"
	"net"
	"time"
)

func expectDenied(r launchRoster, until time.Time) error {
	if !node(r, dispatchRole) {
		return errRefused
	}
	d := net.Dialer{Deadline: until}
	conn, err := d.Dial("unix", path(dispatchRole)+".sock")
	if err != nil {
		return err
	}
	defer conn.Close()
	if conn.SetDeadline(until) != nil || !node(r, dispatchRole) {
		return errRefused
	}
	var b [1]byte
	if n, err := conn.Read(b[:]); n != 0 || err != io.EOF {
		return errRefused
	}
	observe(r, hostRole, "host-denied", proofObservation{})
	return nil
}
