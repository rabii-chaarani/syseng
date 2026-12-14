//go:build darwin && arm64

package main

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func effectiveHostEnrollment(config broker.NativeGoSourceConfig, socketDirectory string) (broker.NativeGoSourceConfig, error) {
	if !filepath.IsAbs(socketDirectory) {
		return config, errors.New("native socket directory must be absolute")
	}
	config.SessionID = rand.Text()
	config.HostPID = os.Getpid()
	config.AdapterPID = 0
	config.UID = uint32(os.Geteuid())
	config.ObservationSocket = filepath.Join(socketDirectory, "o")
	config.DispatchSocket = filepath.Join(socketDirectory, "d")
	return config, nil
}
