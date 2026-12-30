//go:build syseng_codebasegraph && cgo

package broker

import "golang.org/x/sys/unix"

// Darwin can silently omit ancillary data when no control buffer is supplied.
// No descriptor is valid in this protocol, including on rejected messages.
func discardN1Control(control []byte) {
	for len(control) > 0 {
		header, data, rest, err := unix.ParseOneSocketControlMessage(control)
		if err != nil {
			return
		}
		if header.Level == unix.SOL_SOCKET && header.Type == unix.SCM_RIGHTS {
			rights, _ := unix.ParseUnixRights(&unix.SocketControlMessage{Header: header, Data: data})
			for _, fd := range rights {
				_ = unix.Close(fd)
			}
		}
		control = rest
	}
}
