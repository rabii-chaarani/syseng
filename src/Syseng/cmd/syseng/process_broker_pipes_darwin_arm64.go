//go:build darwin && arm64

package main

import (
	"fmt"
	"os"
)

func brokerPipes() (*os.File, *os.File, *os.File, *os.File, error) {
	configRead, configWrite, err := os.Pipe()
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("create broker bootstrap pipe: %w", err)
	}
	readyRead, readyWrite, err := os.Pipe()
	if err != nil {
		closeFiles(configRead, configWrite)
		return nil, nil, nil, nil, fmt.Errorf("create broker readiness pipe: %w", err)
	}
	return configRead, configWrite, readyRead, readyWrite, nil
}
