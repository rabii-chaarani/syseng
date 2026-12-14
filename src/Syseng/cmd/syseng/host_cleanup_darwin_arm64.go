//go:build darwin && arm64

package main

import (
	"context"
	"errors"
	"fmt"
)

func normalizeChildExit(child *nativeChild, err error) error {
	if errors.Is(err, context.Canceled) && child != nil && child.command.ProcessState != nil && child.command.ProcessState.Success() {
		return nil
	}
	return err
}

func nativeChildCleanupError(adapterErr, brokerErr error) error {
	if adapterErr == nil && brokerErr == nil {
		return nil
	}
	return errors.Join(
		wrapChildCleanupError("adapter", adapterErr),
		wrapChildCleanupError("broker", brokerErr),
		errors.New("native session scratch retained because child cleanup was not confirmed"),
	)
}

func wrapChildCleanupError(name string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("wait for native %s child: %w", name, err)
}
