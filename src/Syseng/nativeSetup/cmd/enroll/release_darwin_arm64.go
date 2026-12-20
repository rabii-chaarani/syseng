//go:build syseng_enrollment && cgo

package main

import (
	"io"
	"os"
	"syscall"
)

// The issuer publishes the generation only after independently rechecking
// the jobs and revoking socket access. A leftover empty marker is invalid.
func released(r launchRoster) bool {
	f, err := os.OpenFile(root+"/finish", os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	defer f.Close()
	var generation [32]byte
	if _, err := io.ReadFull(f, generation[:]); err != nil || generation != r.Generation {
		return false
	}
	var x [1]byte
	if n, err := f.Read(x[:]); n != 0 || err != io.EOF {
		return false
	}
	for i := brokerRole; i <= dispatchRole; i++ {
		if !revoked(i) {
			return false
		}
	}
	return true
}
