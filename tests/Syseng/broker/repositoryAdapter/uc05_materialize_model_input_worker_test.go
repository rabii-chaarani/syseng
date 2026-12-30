//go:build darwin && arm64

package repositoryAdapter_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"syscall"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

type startedUC05Worker struct {
	process *broker.RunningWorker
	stdout  *bytes.Buffer
	stderr  *bytes.Buffer
}

func startUC05MaterializationWorker(t *testing.T, ctx context.Context, scratch, input, mode string, args ...string) startedUC05Worker {
	t.Helper()
	scratch, err := canonicalUC05Path(scratch)
	if err != nil {
		t.Fatal(err)
	}
	input, err = canonicalUC05Path(input)
	if err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	executable, err = canonicalUC05Path(executable)
	if err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(contents)
	grant, err := broker.NewWorkerScratchGrant(scratch, input)
	if err != nil {
		t.Fatalf("create production worker grant: %v", err)
	}
	stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
	launch := broker.WorkerLaunch{
		Executable: executable,
		SHA256:     hex.EncodeToString(digest[:]),
		Args:       append([]string{"-test.run=^TestUC05MaterializeModelInputProductionAcceptance$", "--", "sandbox-worker", mode}, args...),
		Grant:      grant,
		Stdout:     stdout,
		Stderr:     stderr,
	}
	process, err := broker.StartWorker(ctx, launch)
	if err != nil {
		t.Fatalf("start production worker: %v", err)
	}
	return startedUC05Worker{process: process, stdout: stdout, stderr: stderr}
}

func uc05WorkerArgs() ([]string, bool) {
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--" {
			return os.Args[i+1:], true
		}
	}
	return nil, false
}

func uc05PermissionDenied(err error) bool {
	return errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM)
}
