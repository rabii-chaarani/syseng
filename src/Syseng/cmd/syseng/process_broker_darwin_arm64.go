//go:build darwin && arm64

package main

import (
	"context"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func startBrokerChild(ctx context.Context, executable string, config broker.NativeGoSourceConfig) (*nativeChild, error) {
	configRead, configWrite, readyRead, readyWrite, err := brokerPipes()
	if err != nil {
		return nil, err
	}
	child, err := startNativeChild(ctx, executable, "broker", []*os.File{configRead, readyWrite}, nil, os.Stderr, config.InvocationTimeout)
	closeFiles(configRead, readyWrite)
	if err != nil {
		closeFiles(configWrite, readyRead)
		return nil, err
	}
	if err := writeBootstrap(ctx, configWrite, config, config.InvocationTimeout); err != nil {
		_ = readyRead.Close()
		return child, err
	}
	if err := awaitBrokerReady(ctx, readyRead, config.InvocationTimeout); err != nil {
		return child, err
	}
	_ = readyRead.Close()
	return child, nil
}
