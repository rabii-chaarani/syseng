package main

import (
	"bytes"
	"os/exec"
)

// commandOutput checks diagnostics from either stream because validation may use both.
func commandOutput(command *exec.Cmd) string {
	var output bytes.Buffer
	if stdout, ok := command.Stdout.(*bytes.Buffer); ok {
		output.Write(stdout.Bytes())
	}
	if stderr, ok := command.Stderr.(*bytes.Buffer); ok {
		output.Write(stderr.Bytes())
	}
	return output.String()
}
