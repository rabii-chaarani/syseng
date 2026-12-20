//go:build syseng_enrollment && cgo

package main

import (
	"syscall"
	"time"
)

func run(role launchRole) error {
	if !installed(role) || syscall.Setrlimit(syscall.RLIMIT_CORE, &syscall.Rlimit{}) != nil {
		return errRefused
	}
	var sockets listeners
	defer sockets.close()
	if role == controllerRole {
		if err := sockets.acquire(); err != nil {
			return err
		}
	}
	r, err := readRoster(time.Now().Add(10 * time.Second))
	if err != nil {
		return err
	}
	return startCohort(role, &sockets, r)
}
