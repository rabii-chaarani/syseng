//go:build syseng_enrollment && cgo

package main

import (
	"net"
	"os"
)

// The launcher can read the failing step before the evidence stream starts.
// Status 80 + (role-1)*16 + step identifies broker, host and dispatch.
type setupFailure int

func (s setupFailure) Error() string          { return "refused installer listener" }
func failure(role launchRole, step int) error { return setupFailure(80 + 16*(int(role)-1) + step) }

func (l *listeners) acquire() error {
	var kernel [4]string
	open := func(role launchRole) (*os.File, int) {
		f, step := activate(role)
		if step != 0 {
			return f, step
		}
		name, err := kernelName(f.Fd(), false)
		if err != nil {
			return f, 14
		}
		for _, prior := range kernel[1:role] {
			if prior == name {
				return f, 15
			}
		}
		kernel[role] = name
		return f, 0
	}
	return l.collect(open, func(role launchRole) string { return kernel[role] }, net.FileListener)
}
