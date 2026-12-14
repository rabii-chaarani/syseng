//go:build darwin && arm64

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

func awaitBrokerReady(parent context.Context, reader *os.File, bound time.Duration) error {
	ctx, cancel := context.WithTimeout(parent, bound)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = reader.Close() })
	defer stop()
	buffered := bufio.NewReader(reader)
	marker, err := buffered.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read broker readiness marker: %w", err)
	}
	if marker != "ready\n" {
		return errors.New("broker returned an invalid readiness marker")
	}
	if _, err := buffered.ReadByte(); err != io.EOF {
		return errors.New("broker readiness pipe contained extra data")
	}
	return nil
}
