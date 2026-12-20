//go:build syseng_enrollment && cgo

package main

import (
	"net"
	"time"
)

// A signed negative-control cohort requires one specific misrouted host
// and one distinct authorized dispatch peer. Neither order is assumed.
func checkedDispatch(l *net.UnixListener, r launchRoster, until time.Time) (*net.UnixConn, error) {
	if l.SetDeadline(until) != nil || !node(r, dispatchRole) {
		return nil, errRefused
	}
	var dispatch *net.UnixConn
	denied := false
	for range 2 {
		conn, err := l.AcceptUnix()
		if err != nil {
			break
		}
		if dispatch == nil && peer(conn, r, dispatchRole)() {
			dispatch = conn
			continue
		}
		if !rejectHost(conn, r, denied) {
			break
		}
		denied = true
	}
	return verifiedDispatch(dispatch, r, denied)
}
