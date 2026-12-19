package main

import "errors"

// This separately installed role exercises the launch identity only. It
// has no credential input, signing facility or client listener.
func managedController(args []string) error {
	const issuer = nativeRoot + "/issuer"
	if len(args) != 0 {
		return errors.New("managed controller rejects arguments")
	}
	if !serviceIdentity("_syseng_ctl", 462) || !installedService(issuer+"/syseng", 462, issuer) {
		return errors.New("managed controller requires the installed controller identity")
	}
	return idleManagedCheck()
}

func installedEntry(role string) func([]string) error {
	switch role {
	case "managed-controller":
		return managedController
	case "managed-broker":
		return managedBroker
	default:
		return nil
	}
}
