//go:build syseng_enrollment && cgo

package main

import (
	"crypto/sha256"
	"net"
	"time"
)

// Set only in a separately reviewed enrollment build. Otherwise all roles
// stop at the route proof and no process key is generated.
var mode string

func bindRoute(conn *net.UnixConn, r launchRoster, role launchRole, until time.Time, client bool) (route, error) {
	other := role
	if client {
		other = controllerRole
	}
	check := peer(conn, r, other)
	digest, err := streamName(conn, client)
	if err != nil {
		return route{}, err
	}
	identity := func() bool {
		now := time.Now()
		if now.Unix() < r.Start || now.Unix() >= r.End || !node(r, role) || !check() {
			return false
		}
		current, err := streamName(conn, client)
		return err == nil && current == digest
	}
	return route{role, conn, until, identity, digest, r.Digest()}, nil
}
func routeObservation(r launchRoster, role launchRole, address [32]byte, event string) {
	// The route-only event carries hashes of the public context, not a grant.
	observe(r, role, event, proofObservation{Controller: r.Scope, Key: address, Receipt: sha256.Sum256([]byte("no-grant-" + names[role])), Ack: r.Digest()})
}
