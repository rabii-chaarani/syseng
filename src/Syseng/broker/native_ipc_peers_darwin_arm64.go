//go:build darwin && arm64

package broker

import (
	"context"
	"fmt"
	"net"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func serveUnixPeers(parent context.Context, listener *net.UnixListener,
	resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error), handlers UnixHandlers) error {
	ctx, cancel := context.WithCancel(parent)
	var pending sync.WaitGroup
	defer func() {
		cancel()
		pending.Wait()
	}()
	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()
	observationsOnly := handlers.serveHostObservationsOnly()
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("accept Unix connection: %w", err)
		}
		if observationsOnly {
			startAdmittedObservationPeer(ctx, conn, resolve, handlers, &pending)
		} else {
			serveUnixConnection(ctx, conn, resolve, handlers)
		}
	}
}

func (handlers UnixHandlers) serveHostObservationsOnly() bool {
	// Independent observers have per-call report routes on their dedicated socket.
	return handlers.HostObservation != nil && handlers.AgentDispatch == nil &&
		handlers.EngineerReview == nil && handlers.EngineerWorkflow == nil
}
