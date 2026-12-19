package main

import (
	"errors"
	"time"
)

// Start only an inert identity check. No registration, application lane
// or grant exists until protected controller enrollment is available.
func managedBroker(args []string) error {
	if len(args) != 0 {
		return errors.New("managed broker rejects arguments")
	}
	if !serviceIdentity("_syseng_test", 461) || !installedService(nativeBroker, 461, nativeInstall, nativeInstall+"/bin") {
		return errors.New("managed broker requires the installed service identity")
	}
	return idleManagedCheck()
}

func idleManagedCheck() error {
	ctx, stop := signalContext()
	defer stop()
	select {
	case <-ctx.Done():
	case <-time.After(30 * time.Second):
	}
	return nil
}
