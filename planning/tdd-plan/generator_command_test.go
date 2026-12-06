package main

import (
	"bytes"
	"os/exec"
)

// generatorCommand uses the public go-run entry point exercised by operators.
func generatorCommand(root, architecture, scaffold, output string) *exec.Cmd {
	args := []string{"run", "./planning/tdd-plan", architecture, scaffold, output}
	command := exec.Command("go", args...)
	command.Dir = root
	command.Stdout = &bytes.Buffer{}
	command.Stderr = &bytes.Buffer{}
	return command
}
