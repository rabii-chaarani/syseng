package broker_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

// Each process writes its own identity only after its confinement checks pass.
// The child publishes readiness after both identities have been written.
func runScopeTree(t *testing.T, role, marker, protected, socket string) {
	checkWorkerScope(t, marker+"."+role, protected, socket)
	if role == "scope-descendant" {
		if err := os.WriteFile(marker+".tmp", []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(marker+".tmp", marker); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		return
	}
	image, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(image, "-test.run=^TestNativeWorkerFixture$", "--", "scope-descendant", marker, protected, socket)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	if err := child.Run(); err != nil {
		t.Fatal(err)
	}
}

func verifyConfinedTree(t *testing.T, worker *broker.RunningWorker, cancel context.CancelFunc, marker, pin string) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- worker.Wait() }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("worker cancellation: %v", err)
			}
		case <-time.After(workerWaitLimit):
			t.Error("worker did not stop")
		}
	}()
	child, err := waitForPIDFile(marker, workerWaitLimit)
	if err != nil || child == worker.PID() {
		t.Fatalf("descendant PID %d: %v", child, err)
	}
	for role, pid := range map[string]int{"scope-tree": worker.PID(), "scope-descendant": child} {
		data, err := os.ReadFile(marker + "." + role)
		if err != nil || string(data) != fmt.Sprintf("%d %s", pid, pin) {
			t.Fatalf("%s identity %q: %v", role, data, err)
		}
		group, err := syscall.Getpgid(pid)
		if err != nil || group != worker.PID() {
			t.Fatalf("%s group %d: %v", role, group, err)
		}
		t.Logf("%s identity %s in group %d passed confinement checks", role, data, group)
	}
	cancel()
	for _, pid := range []int{worker.PID(), child} {
		if err := waitForProcessExit(pid, workerWaitLimit); err != nil {
			t.Error(err)
		}
	}
}
