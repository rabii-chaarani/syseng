//go:build syseng_enrollment && cgo

package main

import (
	"net"
	"time"
)

func accept(s *net.UnixListener, role launchRole, r launchRoster, until time.Time) (*net.UnixConn, error) {
	if r.Probe == 1 && role == dispatchRole {
		return checkedDispatch(s, r, until)
	}
	if s.SetDeadline(until) != nil {
		return nil, errRefused
	}
	for time.Now().Before(until) {
		conn, err := s.AcceptUnix()
		if err != nil {
			return nil, err
		}
		if peer(conn, r, role)() {
			return conn, nil
		}
		conn.Close()
		observe(r, role, "peer-refused", proofObservation{})
	}
	return nil, errRefused
}
