//go:build darwin && arm64

package main

import "os/exec"

type nativeChild struct {
	command *exec.Cmd
	done    chan error
	waited  bool
	waitErr error
}

func pollNativeChild(child *nativeChild) (bool, error) {
	if child == nil {
		return true, nil
	}
	if child.waited {
		return true, child.waitErr
	}
	select {
	case child.waitErr = <-child.done:
		child.waited = true
		return true, child.waitErr
	default:
		return false, nil
	}
}

func waitChild(child *nativeChild) error {
	if child == nil {
		return nil
	}
	if !child.waited {
		child.waitErr = <-child.done
		child.waited = true
	}
	return child.waitErr
}
