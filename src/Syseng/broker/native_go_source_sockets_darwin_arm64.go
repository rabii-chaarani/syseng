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
	peers, err := routes.nativeListeners(cfg)
	if err != nil {
		return err
	}
	count := len(peers)
	started, stopped := make(chan struct{}, count), make(chan error, count)
	for _, p := range peers {
		listeners.Go(func() {
			stopped <- serveUnix(ctx, p.path, p.resolve, p.handlers, func() { started <- struct{}{} })
		})
	}
	if err := awaitNativeSourceSockets(ctx, started, stopped, count); err != nil {
		return err
	}
	if n := routes.needs; n != nil {
		if err := n.activate(ctx); err != nil {
			return err
		}
		defer n.ready.Store(false)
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

func awaitNativeSourceSockets(ctx context.Context, started <-chan struct{}, stopped <-chan error, count int) error {
	for range count {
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

type nativeListener struct {
	path     string
	resolve  unixPeerResolver
	handlers UnixHandlers
}

func (routes nativeGoSourceRoutes) nativeListeners(cfg NativeGoSourceConfig) ([]nativeListener, error) {
	peers := []nativeListener{
		{cfg.ObservationSocket, enrolledSourcePeer("host", cfg.HostPID, cfg.UID, cfg.Caller), UnixHandlers{HostObservation: NewCodexObservationHandler(routes.attempts.Observe)}},
		{cfg.DispatchSocket, enrolledSourcePeer("adapter", cfg.AdapterPID, cfg.UID, cfg.Caller), routes.dispatchHandlers(cfg)},
	}
	if cfg.Examination != nil {
		for i, pid := range []int{cfg.HostPID, cfg.AdapterPID} {
			resolve, err := cfg.examinationPeer(pid, peers[i].resolve)
			if err != nil {
				return nil, err
			}
			peers[i].resolve = resolve
		}
	}
	if n := routes.needs; n != nil {
		handlers, err := n.reviewHandlers()
		if err != nil {
			return nil, err
		}
		peers = append(peers, nativeListener{n.socket, n.resolve, handlers})
	}
	return peers, nil
}

func (n *nativeNeeds) reviewHandlers() (UnixHandlers, error) {
	handlers := UnixHandlers{dedicatedNeedsReview: n}
	handlers.SetEngineerReviewHandler(n.review)
	if handlers.EngineerReview == nil {
		return UnixHandlers{}, errNeedsUnavailable
	}
	return handlers, nil
}
