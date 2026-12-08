//go:build darwin && arm64

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

type hostSession struct {
	socketDirectory string
	executable      string
	config          broker.NativeGoSourceConfig
}

func prepareHostSession(config broker.NativeGoSourceConfig) (*hostSession, error) {
	if err := validateHostLaunchConfig(config); err != nil {
		return nil, err
	}
	directory, err := os.MkdirTemp("/private/tmp", ".s-")
	if err != nil {
		return nil, fmt.Errorf("create private native socket directory: %w", err)
	}
	if err := os.Chmod(directory, 0o700); err != nil {
		_ = os.RemoveAll(directory)
		return nil, fmt.Errorf("protect native socket directory: %w", err)
	}
	config, err = effectiveHostEnrollment(config, directory)
	if err != nil {
		_ = os.RemoveAll(directory)
		return nil, err
	}
	return newHostSession(directory, config)
}

func validateHostLaunchConfig(config broker.NativeGoSourceConfig) error {
	if !filepath.IsAbs(config.ScratchParent) || config.InvocationTimeout <= 0 {
		return errors.New("enabled native source launch requires absolute scratch and a positive invocation bound")
	}
	return nil
}
