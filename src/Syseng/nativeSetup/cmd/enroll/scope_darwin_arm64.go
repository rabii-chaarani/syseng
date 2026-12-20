//go:build syseng_enrollment && cgo

package main

import (
	"time"
)

func admit(role launchRole, r launchRoster) error {
	if !r.WellFormed(false) || time.Now().Unix() < r.Start {
		return errRefused
	}
	for i := brokerRole; i <= dispatchRole; i++ {
		if !node(r, i) {
			return errRefused
		}
	}
	return checkProcess(role, r)
}
