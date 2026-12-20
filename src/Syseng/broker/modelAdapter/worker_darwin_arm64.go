package modeladapter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/workerlaunch"
)

const windowsWorker = false
const macOSWorkerFlag = "SYSENG_ENABLE_MACOS_WORKER"

func runWorker(ctx context.Context, directory, scratch, executable string, args ...string) (_, _ []byte, err error) {
	if os.Getenv(macOSWorkerFlag) != "1" {
		return nil, nil, errors.New("macOS model worker is disabled by configuration")
	}
	if scratch == "" {
		parent, err := tempParentOutsideSnapshot(directory)
		if err != nil {
			return nil, nil, err
		}
		scratch, err = os.MkdirTemp(parent, "syseng-model-validation-")
		if err != nil {
			return nil, nil, fmt.Errorf("create model validation scratch: %w", err)
		}
		defer func() { err = errors.Join(err, os.RemoveAll(scratch)) }()
	}
	grant, err := workerlaunch.NewWorkerScratchGrant(scratch, directory)
	if err != nil {
		return nil, nil, err
	}
	var stdout, stderr bytes.Buffer
	worker, err := workerlaunch.StartWorker(ctx, workerlaunch.WorkerLaunch{
		Executable: executable,
		SHA256:     pinnedSysMLSHA256,
		Args:       args,
		Grant:      grant,
		Stdout:     &stdout,
		Stderr:     &stderr,
	})
	if err != nil {
		return nil, nil, err
	}
	err = worker.Wait()
	return stdout.Bytes(), stderr.Bytes(), err
}
