//go:build syseng_enrollment && cgo

package main

import (
	"syscall"
	"time"
)

const (
	refusedHostLoss     setupFailure = 70
	refusedStaleProcess setupFailure = 71
	refusedExpiry       setupFailure = 72
)

func lostHost(r launchRoster, until time.Time) bool {
	if r.Probe != 1 {
		return false
	}
	// A zombie can briefly remain visible after verified launchd bootout.
	for i := 0; i < 20 && time.Now().Before(until); i++ {
		if syscall.Kill(int(r.Roles[hostRole].PID), 0) == syscall.ESRCH {
			return true
		}
		time.Sleep(25 * time.Millisecond)
	}
	return false
}
