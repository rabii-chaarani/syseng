//go:build syseng_enrollment && cgo

package main

import (
	"net"
	"os"
)

func (l *listeners) importAll(originals [4]*os.File, name func(launchRole) string, convert func(*os.File) (net.Listener, error)) error {
	for role := brokerRole; role <= dispatchRole; role++ {
		f := originals[role]
		if step := rawCheck(f, name(role)); step != 0 {
			return failure(role, step)
		}
		listener, why := convert(f)
		if why != nil {
			return failure(role, 7)
		}
		u, ok := listener.(*net.UnixListener)
		if !ok || u.Addr().String() != name(role) {
			listener.Close()
			return failure(role, 8)
		}
		u.SetUnlinkOnClose(false)
		l[role] = u
	}
	return nil
}
