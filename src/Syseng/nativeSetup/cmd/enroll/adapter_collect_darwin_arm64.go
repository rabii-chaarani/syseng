//go:build syseng_enrollment && cgo

package main

import (
	"net"
	"os"
)

func (l *listeners) collect(open func(launchRole) (*os.File, int), name func(launchRole) string, convert func(*os.File) (net.Listener, error)) (err error) {
	var originals [4]*os.File
	defer func() { err = l.finishImport(originals, err) }()
	for role := brokerRole; role <= dispatchRole; role++ {
		f, step := open(role)
		originals[role] = f
		if f == nil || step != 0 {
			return failure(role, step)
		}
	}
	return l.importAll(originals, name, convert)
}
