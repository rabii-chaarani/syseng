//go:build !windows || !amd64

package modeladapter

import (
	"bytes"
	"context"
	"os/exec"
)

const windowsWorker = false

func run(ctx context.Context, dir, executable string, args ...string) ([]byte, []byte, error) {
	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = dir
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}
