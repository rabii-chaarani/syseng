//go:build syseng_enrollment && cgo

package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"time"

	e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"
)

func enrollPeers(routes [4]route, r launchRoster, until time.Time) error {
	for _, current := range routes[brokerRole:] {
		if !current.valid() {
			return errRefused
		}
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}

	c := e.NewController(r, key, time.Now, alive)
	clear(key)
	if c == nil {
		return errRefused
	}
	defer func() { c.Retire(); observe(r, controllerRole, "retired", proofObservation{}) }()
	if err := exchangeProofs(c, routes, r, until); err != nil {
		return err
	}
	return hold(until, r, func() bool { return c.Ready() && matches(-1, r, controllerRole) })
}
