//go:build darwin && arm64

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func startNativeChild(ctx context.Context, executable, mode string, extraFiles []*os.File, stdin io.Reader, stdout io.Writer, waitDelay time.Duration) (*nativeChild, error) {
	command := exec.CommandContext(ctx, executable, mode)
	command.ExtraFiles, command.Stdin, command.Stdout, command.Stderr = extraFiles, stdin, stdout, os.Stderr
	command.WaitDelay = waitDelay
	command.Cancel = gracefulChildCancel(command)
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start syseng %s child: %w", mode, err)
	}
	child := &nativeChild{command: command, done: make(chan error, 1)}
	go func() {
		child.done <- command.Wait()
		close(child.done)
	}()
	return child, nil
}

func gracefulChildCancel(command *exec.Cmd) func() error {
	return func() error {
		if command.Process == nil {
			return os.ErrProcessDone
		}
		err := command.Process.Signal(syscall.SIGTERM)
		if errors.Is(err, os.ErrProcessDone) {
			return nil
		}
		return err
	}
}
