//go:build (!darwin || !arm64) && (!windows || !amd64)

package modeladapter

import (
	"bytes"
	"context"
	"os/exec"
)

const windowsWorker = false

func runWorker(ctx context.Context, directory, _, executable string, args ...string) ([]byte, []byte, error) {
	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = directory
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}
