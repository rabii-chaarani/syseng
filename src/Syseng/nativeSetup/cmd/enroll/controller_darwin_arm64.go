//go:build syseng_enrollment && cgo

package main

import (
	"crypto/sha256"
	"time"
)

func runController(l *listeners, r launchRoster, until time.Time) error {
	var routes [4]route
	for _, i := range []launchRole{dispatchRole, brokerRole, hostRole} {
		if !node(r, i) {
			return errRefused
		}
		conn, err := accept(l[i], i, r, until)
		if err != nil {
			return err
		}
		defer conn.Close()
		current, err := bindRoute(conn, r, i, until, false)
		if err != nil || current.name != sha256.Sum256([]byte(l[i].Addr().String())) {
			return errRefused
		}
		routes[i] = current
		if l[i].Close() != nil {
			return errRefused
		}
		l[i] = nil
	}
	if err := barrier(routes); err != nil {
		return err
	}
	if mode != "enroll" {
		return finishProbe(routes, r, until)
	}
	return enrollPeers(routes, r, until)
}
