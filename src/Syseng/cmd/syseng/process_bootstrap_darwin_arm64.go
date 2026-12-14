//go:build darwin && arm64

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"
)

func writeBootstrap(parent context.Context, writer *os.File, value any, bound time.Duration) error {
	ctx, cancel := context.WithTimeout(parent, bound)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = writer.Close() })
	err := json.NewEncoder(writer).Encode(value)
	stop()
	closeErr := writer.Close()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.Join(err, closeErr)
}

func readBootstrap(fd uintptr, value any) error {
	file := os.NewFile(fd, "syseng-bootstrap")
	if file == nil {
		return errors.New("child bootstrap descriptor is unavailable")
	}
	defer file.Close()
	return decodeOneJSON(file, value)
}

func closeFiles(files ...*os.File) {
	for _, file := range files {
		if file != nil {
			_ = file.Close()
		}
	}
}

func closeEndpoint(endpoint interface{ Close() error }) {
	if endpoint != nil {
		_ = endpoint.Close()
	}
}
