//go:build syseng_enrollment && cgo

package main

import (
	"net"
	"time"
)

func runClient(role launchRole, r launchRoster, until time.Time) error {
	if r.Probe == 1 && role == hostRole {
		if err := expectDenied(r, until); err != nil {
			return err
		}
	}
	if !node(r, role) || !time.Now().Before(until) {
		return errRefused
	}
	dial := net.Dialer{Deadline: until}
	conn, err := dial.Dial("unix", path(role)+".sock")
	if err != nil {
		return err
	}
	defer conn.Close()
	return useConnection(conn, role, r, until)
}
