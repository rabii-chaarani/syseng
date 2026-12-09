//go:build darwin && arm64

package main

import (
	"context"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
)

func runHostCommand(args []string) error {
	path, err := hostConfigPath(args)
	if err != nil {
		return err
	}
	config, err := loadNativeGoSourceConfig(path)
	if err != nil {
		return err
	}
	ctx, cancel := signalContext()
	defer cancel()
	if !config.Enabled {
		return codexAdapter.ServeSourceGenerationMCPWithBroker(ctx, false, nil)
	}
	config.DesignEnabled = os.Getenv("SYSENG_ENABLE_NATIVE_DESIGN") == "1"
	return runNativeGoHost(ctx, config)
}

func runNativeGoHost(parent context.Context, config broker.NativeGoSourceConfig) error {
	session, err := prepareHostSession(config)
	if err != nil {
		return err
	}
	return session.run(parent)
}
