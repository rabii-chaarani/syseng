//go:build syseng_enrollment && cgo

package main

import e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"

// The launcher and protocol use the same typed roster and role ordering.
type launchRoster = e.Roster
type launchRole = e.Role
type proofObservation = e.Observation

const (
	controllerRole = e.ControllerRole
	brokerRole     = e.Broker
	hostRole       = e.Host
	dispatchRole   = e.Dispatch
)

var errRefused = e.ErrRefused
