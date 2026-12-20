//go:build syseng_enrollment && cgo

package main

import (
	"net"
)

func peer(conn *net.UnixConn, r launchRoster, role launchRole) func() bool {
	return func() bool {
		raw, err := conn.SyscallConn()
		if err != nil {
			return false
		}
		ok := false
		err = raw.Control(func(fd uintptr) { ok = matches(int(fd), r, role) })
		return err == nil && ok && alive(r)
	}
}
