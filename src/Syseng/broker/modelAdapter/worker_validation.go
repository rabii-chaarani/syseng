package modeladapter

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const windowsWorkerFlag = "SYSENG_ENABLE_WINDOWS_WORKER"

var errWindowsWorkerDisabled = errors.New("Windows model worker is disabled by configuration")

type workerInfrastructureError struct{ cause error }

func (e workerInfrastructureError) Error() string { return e.cause.Error() }
func (e workerInfrastructureError) Unwrap() error { return e.cause }

func workerInfrastructure(err error) error {
	if err == nil {
		return nil
	}
	return workerInfrastructureError{cause: err}
}

func isWorkerInfrastructureError(err error) bool {
	var failure workerInfrastructureError
	return errors.As(err, &failure)
}

func workerReportUnavailable(output []byte, err error) bool {
	return err != nil && (len(output) == 0 || isWorkerInfrastructureError(err))
}

func workerAvailability() error {
	if windowsWorker && os.Getenv(windowsWorkerFlag) != "1" {
		return errWindowsWorkerDisabled
	}
	return nil
}

func runModelValidation(ctx context.Context, snapshot, workDir, executable string, args ...string) ([]byte, []byte, error) {
	if !windowsWorker {
		return runWorker(ctx, workDir, "", executable, args...)
	}
	parent, err := tempParentOutsideSnapshot(snapshot)
	if err != nil {
		return nil, nil, err
	}
	scratch, err := os.MkdirTemp(parent, "syseng-model-validation-")
	if err != nil {
		return nil, nil, fmt.Errorf("create model validation scratch: %w", err)
	}
	stdout, stderr, runErr := runWorker(ctx, workDir, scratch, executable, args...)
	return stdout, stderr, errors.Join(runErr, workerInfrastructure(os.RemoveAll(scratch)))
}

func removeModelWorkspace(path string, result *contracts.ModelEvidenceResult) {
	err := os.RemoveAll(path)
	if !windowsWorker || err == nil {
		return
	}
	reason := fmt.Sprintf("remove model adapter workspace: %v", err)
	if result.Blocker != nil {
		reason = *result.Blocker + "\n" + reason
	}
	*result = blocked(result.Scope, reason)
}
