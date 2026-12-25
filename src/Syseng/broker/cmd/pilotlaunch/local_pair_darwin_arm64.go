//go:build (syseng_pilot || syseng_codebasegraph) && cgo

package main

import (
	"errors"
	"os"
	"syscall"
)

func socketPair() ([2]*os.File, error) {
	var pair [2]*os.File
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		return pair, err
	}
	syscall.CloseOnExec(fds[0])
	syscall.CloseOnExec(fds[1])
	pair[0] = os.NewFile(uintptr(fds[0]), "pilot-pipe")
	pair[1] = os.NewFile(uintptr(fds[1]), "pilot-pipe")
	if pair[0] == nil || pair[1] == nil {
		closePair(pair)
		return [2]*os.File{}, errors.New("bootstrap refused")
	}
	return pair, nil
}

func closePair(pair [2]*os.File) {
	for _, file := range pair {
		if file != nil {
			_ = file.Close()
		}
	}
}
