//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"net"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func startAdmittedObservationPeer(ctx context.Context, conn *net.UnixConn,
	resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error), handlers UnixHandlers,
	pending *sync.WaitGroup) {
	caller, err := resolve(ctx, conn)
	if err != nil || !authorizedObservationCaller(caller) {
		_ = json.NewEncoder(conn).Encode(unixReply{Error: "peer identity unavailable"})
		_ = conn.Close()
		return
	}
	bound := func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		return caller, nil
	}
	pending.Go(func() { serveUnixConnection(ctx, conn, bound, handlers) })
}
