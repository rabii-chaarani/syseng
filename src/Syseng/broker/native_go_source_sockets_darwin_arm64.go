//go:build darwin && arm64

package broker

import (
	"context"
	"sync"
)

func serveNativeGoSourceSockets(parent context.Context, cfg NativeGoSourceConfig, routes nativeGoSourceRoutes, ready func() error) error {
	ctx, cancel := context.WithCancel(parent)
	var listeners sync.WaitGroup
	defer func() {
		cancel()
		listeners.Wait()
	}()
	started, stopped := make(chan struct{}, 2), make(chan error, 2)
	markReady := func() { started <- struct{}{} }
	listeners.Go(func() {
		handlers := UnixHandlers{HostObservation: NewCodexObservationHandler(routes.attempts.Observe)}
		stopped <- serveUnix(ctx, cfg.ObservationSocket, enrolledSourcePeer("host", cfg.HostPID, cfg.UID, cfg.Caller), handlers, markReady)
	})
	listeners.Go(func() {
		stopped <- serveUnix(ctx, cfg.DispatchSocket, enrolledSourcePeer("adapter", cfg.AdapterPID, cfg.UID, cfg.Caller), routes.dispatchHandlers(cfg), markReady)
	})
	if err := awaitNativeSourceSockets(ctx, started, stopped); err != nil {
		return err
	}
	if err := ready(); err != nil {
		return err
	}
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func awaitNativeSourceSockets(ctx context.Context, started <-chan struct{}, stopped <-chan error) error {
	for range 2 {
		select {
		case <-started:
		case err := <-stopped:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return ctx.Err()
}
