//go:build darwin && arm64

package main

import (
	"context"
	"io"
)

type nativeHostChildren struct {
	cancel        context.CancelFunc
	adapter       *nativeChild
	broker        *nativeChild
	adapterInput  io.ReadCloser
	adapterOutput io.WriteCloser
}

func nativeChildPID(child *nativeChild) int {
	if child == nil || child.command == nil || child.command.Process == nil {
		return 0
	}
	return child.command.Process.Pid
}

func startNativeHostAdapter(children *nativeHostChildren, ctx context.Context, session *hostSession) error {
	cfg := adapterBootstrap{
		Enabled: true, DesignEnabled: session.config.DesignEnabled, DispatchSocket: session.config.DispatchSocket,
	}
	if index := session.config.Examination; index != nil {
		cfg.ExaminationScope, cfg.ExaminationSnapshot = index.Directory, index.Scope.SnapshotId
	}
	child, input, output, err := startAdapterChild(ctx, session.executable, session.config.InvocationTimeout, cfg)
	children.adapter, children.adapterInput, children.adapterOutput = child, input, output
	return err
}

func startNativeHostBroker(children *nativeHostChildren, ctx context.Context, session *hostSession) error {
	child, err := startBrokerChild(ctx, session.executable, session.config)
	children.broker = child
	return err
}

func cleanupNativeHostChildren(children *nativeHostChildren) error {
	children.cancel()
	closeEndpoint(children.adapterInput)
	closeEndpoint(children.adapterOutput)
	adapterErr := normalizeChildExit(children.adapter, waitChild(children.adapter))
	brokerErr := normalizeChildExit(children.broker, waitChild(children.broker))
	return nativeChildCleanupError(adapterErr, brokerErr)
}
