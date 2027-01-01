package modeladapter

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

const windowsWorker = true

func runWorker(ctx context.Context, directory, scratch, executable string, args ...string) ([]byte, []byte, error) {
	// The worker starts in scratch. Shorten only explicit model inputs, keeping
	// their identities and the selected source set intact on long command lines.
	if len(windows.ComposeCommandLine(append([]string{executable}, args...))) > 30000 {
		args = append([]string(nil), args...)
		for i, arg := range args {
			if !filepath.IsAbs(arg) || !strings.EqualFold(filepath.Ext(arg), ".sysml") {
				continue
			}
			selected, err := filepath.Rel(directory, arg)
			if err != nil || !filepath.IsLocal(selected) {
				continue
			}
			if rel, err := filepath.Rel(scratch, arg); err == nil && len(rel) < len(arg) {
				args[i] = rel
			}
		}
	}
	return runPinnedWindowsWorker(ctx, scratch, executable, windowsSysMLSHA256, args...)
}

func runPinnedWindowsWorker(ctx context.Context, dir, executable, expectedSHA256 string, args ...string) (stdout, stderr []byte, err error) {
	if err := workerAvailability(); err != nil {
		return nil, nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	image, err := openWorkerImage(executable)
	if err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, workerInfrastructure(image.file.Close())) }()
	if err := image.checkPin(expectedSHA256); err != nil {
		return nil, nil, err
	}
	sid, err := newWorkerSID()
	if err != nil {
		return nil, nil, err
	}
	token, err := openWorkerToken(sid)
	if err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, workerInfrastructure(token.Close())) }()
	scratch, err := openWorkerScratch(dir, sid)
	if err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, workerInfrastructure(scratch.close())) }()
	capture, err := openWorkerCapture()
	if err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, workerInfrastructure(capture.close())) }()
	job, err := newWindowsWorkerJob()
	if err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, workerInfrastructure(job.close())) }()
	job.child, err = startSuspendedWorker(token, scratch.path, executable, args, capture)
	if err := errors.Join(err, capture.stdout.closeWriter(), capture.stderr.closeWriter()); err != nil {
		return nil, nil, err
	}
	if err := image.verify(job.child.Process); err != nil {
		return nil, nil, err
	}
	if err := verifyWindowsWorkerToken(job.child.Process, sid); err != nil {
		return nil, nil, err
	}
	if err := job.assign(); err != nil {
		return nil, nil, err
	}
	return runAssignedWorker(ctx, job, capture)
}

func runAssignedWorker(ctx context.Context, job *windowsWorkerJob, capture *workerCapture) ([]byte, []byte, error) {
	observer, observe := ctx.(interface {
		observeWindowsWorker(stage string, process, job windows.Handle)
	})
	if observe {
		observer.observeWindowsWorker("before-first-resume", job.child.Process, job.handle)
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if count, err := windows.ResumeThread(job.child.Thread); err != nil || count != 1 {
		return nil, nil, fmt.Errorf("resume original model worker, suspend count %d: %v", count, err)
	}
	runErr := job.wait(ctx)
	if observe && (errors.Is(runErr, context.Canceled) || errors.Is(runErr, context.DeadlineExceeded)) {
		observer.observeWindowsWorker("before-cancel", job.child.Process, job.handle)
	}
	if err := job.drain(); err != nil {
		return nil, nil, workerInfrastructure(errors.Join(runErr, err))
	}
	if observe {
		observer.observeWindowsWorker("after-drain", job.child.Process, job.handle)
	}
	stdout, stderr, captureErr := capture.finish()
	if runErr != nil {
		return stdout, stderr, workerInfrastructure(errors.Join(runErr, captureErr))
	}
	var exitCode uint32
	if err := windows.GetExitCodeProcess(job.child.Process, &exitCode); err != nil {
		return stdout, stderr, workerInfrastructure(errors.Join(err, captureErr))
	}
	if exitCode != 0 {
		return stdout, stderr, errors.Join(fmt.Errorf("model worker exited with status %d", exitCode), workerInfrastructure(captureErr))
	}
	return stdout, stderr, workerInfrastructure(captureErr)
}
