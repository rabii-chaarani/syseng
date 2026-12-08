//go:build darwin && arm64

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func loadNativeGoSourceConfig(path string) (broker.NativeGoSourceConfig, error) {
	var empty broker.NativeGoSourceConfig
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 {
		return empty, errors.New("deployment config must be a trusted regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return empty, fmt.Errorf("open deployment config: %w", err)
	}
	defer file.Close()
	var config broker.NativeGoSourceConfig
	if err := decodeOneJSON(file, &config); err != nil {
		return empty, fmt.Errorf("decode deployment config: %w", err)
	}
	return config, nil
}

func decodeOneJSON(reader io.Reader, value any) error {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		return errors.New("bootstrap must contain exactly one JSON value")
	}
	return nil
}
