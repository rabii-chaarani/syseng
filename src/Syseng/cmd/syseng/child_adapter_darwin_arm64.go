//go:build darwin && arm64

package main

import (
	"context"
	"errors"
	"io"

	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
)

func runAdapterChild(args []string) error {
	if len(args) != 0 {
		return errors.New("adapter child does not accept command-line bootstrap data")
	}
	var config adapterBootstrap
	if err := readBootstrap(3, &config); err != nil {
		return err
	}
	ctx, cancel := signalContext()
	defer cancel()
	if !config.Enabled {
		return normalizeAdapterExit(codexAdapter.ServeSourceGenerationMCPWithBroker(ctx, false, nil))
	}
	sender, err := newAgentDispatchSender(config.DispatchSocket)
	if err != nil {
		return err
	}
	if config.ExaminationSnapshot != "" {
		return normalizeAdapterExit(codexAdapter.ServeExaminationMCP(ctx, sender, config.DesignEnabled, config.ExaminationScope, config.ExaminationSnapshot))
	}
	if config.DesignEnabled {
		return normalizeAdapterExit(codexAdapter.ServeNativeDesignMCPWithBroker(ctx, sender))
	}
	return normalizeAdapterExit(codexAdapter.ServeSourceGenerationMCPWithBroker(ctx, true, sender))
}

func normalizeAdapterExit(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
