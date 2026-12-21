package broker_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func TestWorkerGrantCannotReplayAfterPinFailure(t *testing.T) {
	dir := privateWorkerScratch(t)
	defer checkImageCleanup(t, dir)
	marker := filepath.Join(dir, "launched")
	launch := workerFixture(t, dir, "write", marker)
	invalid := launch
	invalid.SHA256 = sha256Hex([]byte("different executable"))
	requireWorkerRefusal(t, invalid, "does not match its pin")
	requireWorkerRefusal(t, launch, "already been used")
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("unexpected launch marker after denial: %v", err)
	}
}

func TestWorkerGrantCopySharesAdmission(t *testing.T) {
	dir := privateWorkerScratch(t)
	defer checkImageCleanup(t, dir)
	launch := workerFixture(t, dir, "write", filepath.Join(dir, "marker"))
	duplicate := launch
	duplicate.Grant = new(*launch.Grant)
	worker, err := broker.StartWorker(t.Context(), launch)
	if err != nil {
		t.Fatal(err)
	}
	if err := worker.Wait(); err != nil {
		t.Fatal(err)
	}
	requireWorkerRefusal(t, duplicate, "already been used")
	launch.SHA256 = "invalid"
	requireWorkerRefusal(t, launch, "already been used")
}

func requireWorkerRefusal(t *testing.T, launch broker.WorkerLaunch, reason string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	worker, err := broker.StartWorker(ctx, launch)
	if worker != nil {
		cancel()
		t.Fatalf("expected refusal %q, launched worker %d (wait: %v)", reason, worker.PID(), worker.Wait())
	}
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("expected refusal %q, got %v", reason, err)
	}
}

func checkImageCleanup(t *testing.T, scratch string) {
	t.Helper()
	images, err := filepath.Glob(filepath.Join(filepath.Dir(scratch), ".syseng-worker-image-*"))
	if err != nil || len(images) != 0 {
		t.Errorf("staged images after launch: %v, %v", images, err)
	}
}
