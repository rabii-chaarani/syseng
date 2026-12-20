//go:build syseng_enrollment && cgo

package main

import (
	"io"
	"time"
)

func finishProbe(routes [4]route, r launchRoster, until time.Time) error {
	for _, current := range routes[brokerRole:] {
		var extra [1]byte
		if count, err := current.conn.Read(extra[:]); count != 0 || err != io.EOF || !current.valid() {
			return errRefused
		}
	}
	for _, route := range routes[brokerRole:] {
		if err := route.conn.Close(); err != nil {
			return err
		}
		routeObservation(r, route.role, route.name, "control-route")
	}
	return hold(until, r, func() bool { return alive(r) && matches(-1, r, controllerRole) })
}
