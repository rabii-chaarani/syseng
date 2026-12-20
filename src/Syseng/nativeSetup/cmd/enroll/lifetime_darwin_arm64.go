//go:build syseng_enrollment && cgo

package main

import (
	"os"
	"time"
)

func checkProcess(role launchRole, r launchRoster) error {
	if r.Roles[role].PID != uint32(os.Getpid()) {
		if role == hostRole && r.Probe == 1 && time.Now().Unix() < r.End {
			return refusedStaleProcess
		}
		return errRefused
	}
	if !matches(-1, r, role) {
		return errRefused
	}
	if time.Now().Unix() >= r.End {
		return refusedExpiry
	}
	return nil
}
