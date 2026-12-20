//go:build syseng_enrollment && cgo

package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"time"

	e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"
)

func enrollClient(current route, sock *net.UnixConn, r launchRoster, role launchRole, until time.Time) error {
	if !current.valid() {
		return errRefused
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}

	p := e.NewParticipant(r, role, key, time.Now, alive)
	clear(key)
	if p == nil {
		return errRefused
	}
	if err = p.Exchange(sock, until, current.identity); err != nil {
		return err
	}
	obs, err := p.Observation()
	if err != nil {
		return err
	}
	observe(r, role, "participant-ack-closed", obs)
	return nil
}
