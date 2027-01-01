//go:build !workspace || !cgo

package main

import "errors"

func runWorkspace([]string) error {
	return errors.New("workspace requires a workspace build with native engineer authentication")
}
