//go:build syseng_enrollment && cgo

package main

import (
	"time"
)

func startCohort(role launchRole, sockets *listeners, r launchRoster) error {
	if err := admit(role, r); err != nil {
		return err
	}
	if !corroborate(&r) || !matches(-1, r, role) {
		return errRefused
	}
	now := time.Now()
	until := now.Add(time.Unix(r.End, 0).Sub(now))
	if !until.After(now) || now.Unix() < r.Start {
		return errRefused
	}
	if role == controllerRole {
		return runController(sockets, r, until)
	}
	return runClient(role, r, until)
}
