//go:build syseng_enrollment && cgo

package main

import (
	"io"
	"net"
)

func finishClientProbe(current route, sock *net.UnixConn, r launchRoster, role launchRole) error {
	if sock.CloseWrite() != nil {
		return errRefused
	}
	var extra [1]byte
	if n, err := sock.Read(extra[:]); n != 0 || err != io.EOF {
		return errRefused
	}
	if err := sock.Close(); err != nil {
		return err
	}
	routeObservation(r, role, current.name, "client-route")
	return nil
}
