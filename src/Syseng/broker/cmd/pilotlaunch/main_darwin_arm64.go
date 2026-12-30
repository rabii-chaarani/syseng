//go:build syseng_pilot && cgo && darwin && arm64

package main

import (
	"errors"
	"fmt"
	"os"
)

const pilotRoot = "/private/var/db/syseng-codebasegraph-pilot"

const (
	roleBootstrap  = "bootstrap"
	roleController = "controller"
	roleBroker     = "broker"
	roleHost       = "host"
	roleAdapter    = "adapter"
)

var buildRole = roleBroker

type pilotRefusal string

func (p pilotRefusal) Error() string { return string(p) }

func refuse(role, phase string) error { return pilotRefusal(role + "." + phase) }

func roleForLaunch(args []string) (string, error) {
	if len(args) != 0 {
		return "", errors.New("arguments refused")
	}
	switch buildRole {
	case roleBootstrap, roleController, roleBroker, roleHost, roleAdapter:
		return buildRole, nil
	default:
		return "", errors.New("role refused")
	}
}

func main() {
	role, err := roleForLaunch(os.Args[1:])
	if err == nil {
		err = runRole(role)
	}
	if err != nil {
		var phase pilotRefusal
		if errors.As(err, &phase) {
			_, _ = fmt.Fprintf(os.Stderr, "SYSENG_PILOT_REFUSED %s\n", phase)
		} else {
			_, _ = fmt.Fprintf(os.Stderr, "SYSENG_PILOT_REFUSED %s.handoff\n", buildRole)
		}
		os.Exit(1)
	}
}
