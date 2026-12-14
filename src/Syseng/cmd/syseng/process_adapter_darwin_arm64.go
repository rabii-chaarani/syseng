//go:build darwin && arm64

package main

import (
	"context"
	"io"
	"os"
	"time"
)

func startAdapterChild(ctx context.Context, executable string, waitDelay time.Duration, bootstrap adapterBootstrap) (*nativeChild, io.ReadCloser, io.WriteCloser, error) {
	pipes, err := newAdapterPipes()
	if err != nil {
		return nil, nil, nil, err
	}
	child, err := startNativeChild(ctx, executable, "adapter", []*os.File{pipes.configRead}, pipes.adapterStdin, pipes.adapterStdout, waitDelay)
	closeAdapterChildEnds(pipes)
	if err != nil {
		closeAdapterHostEnds(pipes)
		return nil, nil, nil, err
	}
	if err := writeBootstrap(ctx, pipes.configWrite, bootstrap, waitDelay); err != nil {
		closeAdapterHostEnds(pipes)
		return child, nil, nil, err
	}
	return child, pipes.hostFromAdapter, pipes.hostToAdapter, nil
}
