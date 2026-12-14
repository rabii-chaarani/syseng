//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type unixPeerResolver func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error)

func requireBoundUnixAgentCaller(expected contracts.AuthenticatedCaller, resolve unixPeerResolver) unixPeerResolver {
	return func(ctx context.Context, conn *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		caller, err := resolve(ctx, conn)
		if err != nil || caller != expected {
			return contracts.AuthenticatedCaller{}, errors.New("peer is outside the enrolled adapter session")
		}
		return caller, nil
	}
}

func startBoundUnixAgentPeer(ctx context.Context, conn *net.UnixConn,
	resolve unixPeerResolver, handlers UnixHandlers,
	pending *sync.WaitGroup) {
	caller, err := resolve(ctx, conn)
	if err != nil || !authorizedUnixAgentCaller(caller) {
		_ = json.NewEncoder(conn).Encode(unixReply{Error: "peer identity unavailable"})
		_ = conn.Close()
		return
	}
	bound := func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		return caller, nil
	}
	pending.Go(func() { serveUnixConnection(ctx, conn, bound, handlers) })
}
