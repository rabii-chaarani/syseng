//go:build darwin && arm64

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func newHostSession(directory string, config broker.NativeGoSourceConfig) (*hostSession, error) {
	executable, err := nativeExecutable()
	if err != nil {
		_ = os.RemoveAll(directory)
		return nil, err
	}
	return &hostSession{socketDirectory: directory, executable: executable, config: config}, nil
}

func nativeExecutable() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve syseng executable: %w", err)
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("resolve syseng executable path: %w", err)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve syseng executable path: %w", err)
	}
	return path, nil
}
