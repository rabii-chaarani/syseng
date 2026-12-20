//go:build syseng_enrollment && cgo

package main

import (
	"net"
)

func rejectHost(conn *net.UnixConn, r launchRoster, denied bool) bool {
	wrong := !denied && peer(conn, r, hostRole)() && !peer(conn, r, dispatchRole)()
	if conn.Close() != nil || !wrong {
		return false
	}
	observe(r, dispatchRole, "controller-denied-host", proofObservation{})
	return true
}
func verifiedDispatch(dispatch *net.UnixConn, r launchRoster, denied bool) (*net.UnixConn, error) {
	if denied && dispatch != nil && peer(dispatch, r, dispatchRole)() {
		return dispatch, nil
	}
	if dispatch != nil {
		dispatch.Close()
	}
	return nil, errRefused
}
