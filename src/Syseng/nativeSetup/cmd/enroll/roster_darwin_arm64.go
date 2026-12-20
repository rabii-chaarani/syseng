//go:build syseng_enrollment && cgo

package main

import (
	"encoding/binary"
	"io"
	"os"
	"syscall"
	"time"
)

func readRoster(until time.Time) (launchRoster, error) {
	var r launchRoster
	for time.Now().Before(until) {
		f, err := os.OpenFile(root+"/roster", os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			if !os.IsNotExist(err) && !os.IsPermission(err) {
				return r, errRefused
			}
			time.Sleep(25 * time.Millisecond)
			continue
		}
		defer f.Close()
		return decodeRoster(f)
	}
	return r, errRefused
}

func decodeRoster(f *os.File) (launchRoster, error) {
	var r launchRoster
	if !rosterFile(f, binary.Size(r)) {
		return r, errRefused
	}
	if binary.Read(f, binary.BigEndian, &r) != nil {
		return r, errRefused
	}
	var x [1]byte
	if n, err := f.Read(x[:]); n != 0 || err != io.EOF {
		return r, errRefused
	}
	return r, nil
}
