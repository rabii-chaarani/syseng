package firstneeds

import (
	"context"
	"crypto/ed25519"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// InstallSpec is supplied out of band by the deployment controller. There
// is deliberately no endpoint for submitting it on an application lane.
type InstallSpec struct {
	Installation              string
	Caller                    api.AuthenticatedCaller
	Profile                   string
	State                     State
	EntrySHA256               string
	Records, Journal, Control string
	Roles                     [2]Role
}

type Role struct {
	Channel bc.UC01ManagedChannel
	Public  ed25519.PublicKey
	PID     int64
}

type Challenge struct {
	Installation, Manifest, Nonce string
	Channel                       bc.UC01ManagedChannel
	Request                       Request
}

// Peer must be a controller-owned connection to the enrolled process.
// The broker sends challenges only for requests matched at admission.
type Peer interface {
	Respond(context.Context, Challenge) ([]byte, error)
}

// A protected launcher supplies the independent process and lane evidence.
// Never deserialize this capability or its answers from a DesignCall.
type Endpoint interface {
	Peer
	Observe(context.Context, Role, Request) (bc.UC01ManagedMessageEvidence, error)
}
