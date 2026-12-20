//go:build syseng_enrollment && cgo

package main

import (
	"crypto/sha256"
	"net"
)

func streamName(conn *net.UnixConn, remote bool) ([32]byte, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return [32]byte{}, err
	}
	var name string
	if err = raw.Control(func(fd uintptr) { name, _ = kernelName(fd, remote) }); err != nil || name == "" {
		return [32]byte{}, errRefused
	}
	return sha256.Sum256([]byte(name)), nil
}
