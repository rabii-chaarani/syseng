//go:build syseng_enrollment && cgo

package main

import (
	"net"
)

type listeners [4]*net.UnixListener

func (l *listeners) close() {
	for i, s := range l {
		if s != nil {
			s.Close()
			l[i] = nil
		}
	}
}
