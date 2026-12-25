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
	bindAgentBeforeRead := handlers.bindAgentBeforeRead()
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("accept Unix connection: %w", err)
		}
		if bindAgentBeforeRead {
			startBoundUnixAgentPeer(ctx, conn, resolve, handlers, &pending)
		} else if handlers.dedicatedNeedsReview != nil {
			// An idle peer must not monopolize the only review listener.
			pending.Go(func() { serveUnixConnection(ctx, conn, resolve, handlers) })
		} else {
			serveUnixConnection(ctx, conn, resolve, handlers)
		}
	}
}

func (handlers UnixHandlers) bindAgentBeforeRead() bool {
	return handlers.dedicatedAgentDispatch || handlers.HostObservation != nil && handlers.AgentDispatch == nil &&
		handlers.EngineerReview == nil && handlers.EngineerWorkflow == nil
}
