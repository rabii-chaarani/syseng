//go:build syseng_enrollment && cgo

package main

import (
	"net"
	"time"
)

func useConnection(conn net.Conn, role launchRole, r launchRoster, until time.Time) error {
	sock, ok := conn.(*net.UnixConn)
	if !ok || !node(r, role) {
		return errRefused
	}
	current, err := bindRoute(sock, r, role, until, true)
	if err != nil || current.join() != nil {
		return errRefused
	}
	if mode == "enroll" {
		err = enrollClient(current, sock, r, role, until)
	} else {
		err = finishClientProbe(current, sock, r, role)
	}
	if err != nil {
		return err
	}
	return hold(until, r, func() bool { return alive(r) && matches(-1, r, role) })
}
