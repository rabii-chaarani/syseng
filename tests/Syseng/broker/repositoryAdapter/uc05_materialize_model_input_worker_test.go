//go:build darwin && arm64

package repositoryAdapter_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type startedUC05Worker struct {
	process *broker.RunningWorker
	stdout  *bytes.Buffer
	stderr  *bytes.Buffer
}

func startUC05MaterializationWorker(t *testing.T, ctx context.Context, scratch, input, mode string, args ...string) startedUC05Worker {
	t.Helper()
	executable, err := os.Executable()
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
		Args:       append([]string{"-test.run=^TestUC05MaterializationWorkerProbe$", "--", mode}, args...),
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

func TestUC05MaterializationProtectionParent(t *testing.T) {
	if os.Getenv("SYSENG_UC05_WORKER_PARENT") != "1" {
		return
	}
	// The watcher must cover the real adapter load as well as the writable control.
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	scope := contracts.EvidenceScope{ProjectId: os.Getenv("SYSENG_UC05_PROJECT"), SnapshotId: os.Getenv("SYSENG_UC05_SNAPSHOT")}
	if err := loadMaterializedModel(t, os.Getenv("SYSENG_UC05_ROOT"), scope); err != nil {
		t.Fatal(err)
	}
	t.Log("UC05_OBSERVED_ADAPTER_LOAD")
	input := os.Getenv("SYSENG_UC05_POLICY_INPUT")
	output := os.Getenv("SYSENG_UC05_OUTPUT")
	scratch := filepath.Join(output, "worker-scratch")
	if err := os.Mkdir(scratch, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		t.Fatalf("create worker scratch: %v", err)
	}
	if info, err := os.Stat(scratch); err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("worker scratch is not private: info=%v err=%v", info, err)
	}
	marker := filepath.Join(scratch, "provider-output-writable")
	renameTarget := filepath.Join(scratch, "renamed-input")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	worker := startUC05MaterializationWorker(t, ctx, scratch, input, "protection", input, scratch, marker, renameTarget)
	waited := false
	t.Cleanup(func() {
		if !waited {
			cancel()
			_ = worker.process.Wait()
		}
	})
	if err := worker.process.Wait(); err != nil {
		waited = true
		t.Fatalf("production worker protection probe: %v\nstdout=%s\nstderr=%s", err, worker.stdout, worker.stderr)
	}
	waited = true
	observation, err := os.ReadFile(marker)
	if err != nil || string(observation) != "scratch=write; input=permission-denied; root-rename=permission-denied" {
		t.Fatalf("worker observation = %q, %v", observation, err)
	}
	if _, err := os.Stat(renameTarget); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("worker moved the disposable input root: %v", err)
	}
}

func TestUC05MaterializationWorkerProbe(t *testing.T) {
	args, ok := uc05WorkerArgs()
	if !ok {
		return
	}
	if len(args) == 0 {
		t.Fatal("worker probe mode is missing")
	}
	switch args[0] {
	case "protection":
		if len(args) != 5 {
			t.Fatalf("protection probe args = %v", args)
		}
		input, scratch, marker, renameTarget := args[1], args[2], args[3], args[4]
		if !pathWithin(scratch, renameTarget) {
			t.Fatal("rename destination must be in writable scratch")
		}
		if !pathWithin(scratch, marker) {
			t.Fatalf("worker marker %q is outside scratch %q", marker, scratch)
		}
		if _, err := os.ReadFile(filepath.Join(input, materializationEntry)); err != nil {
			t.Fatalf("read assigned model input: %v", err)
		}
		if err := os.WriteFile(marker, []byte("scratch=write"), 0o600); err != nil {
			t.Fatalf("write assigned worker scratch: %v", err)
		}
		writeErr := os.WriteFile(filepath.Join(input, "unexpected.sysml"), []byte("denied"), 0o600)
		if !uc05PermissionDenied(writeErr) {
			t.Fatalf("input write error = %v, want EACCES or EPERM", writeErr)
		}
		if err := os.Rename(input, renameTarget); !uc05PermissionDenied(err) {
			t.Fatalf("input root rename error = %v, want EACCES or EPERM", err)
		}
		if err := os.WriteFile(marker, []byte("scratch=write; input=permission-denied; root-rename=permission-denied"), 0o600); err != nil {
			t.Fatalf("record worker permission observations: %v", err)
		}
	case "lifecycle":
		if len(args) != 7 {
			t.Fatalf("lifecycle probe args = %v", args)
		}
		input, scratch, outcome, ready, pidFile, release := args[1], args[2], args[3], args[4], args[5], args[6]
		if _, err := os.ReadFile(filepath.Join(input, materializationEntry)); err != nil {
			t.Fatalf("read assigned model input: %v", err)
		}
		childReady := filepath.Join(scratch, "descendant-ready")
		child := exec.Command(os.Args[0], "-test.run=^TestUC05MaterializationWorkerProbe$", "--", "descendant", childReady)
		if err := child.Start(); err != nil {
			t.Fatalf("start controlled descendant: %v", err)
		}
		deadline := time.Now().Add(10 * time.Second)
		for {
			if _, err := os.Stat(childReady); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("controlled descendant did not become ready")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := os.WriteFile(pidFile, []byte(fmt.Sprint(child.Process.Pid)), 0o600); err != nil {
			t.Fatalf("record controlled descendant PID: %v", err)
		}
		if err := os.WriteFile(ready, []byte("ready"), 0o600); err != nil {
			t.Fatalf("record provider readiness: %v", err)
		}
		deadline = time.Now().Add(20 * time.Second)
		for {
			if _, err := os.Stat(release); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("worker lifecycle probe timed out")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if outcome == "failure" {
			os.Exit(23)
		}
		if outcome != "success" {
			t.Fatalf("unknown lifecycle outcome %q", outcome)
		}
	case "descendant":
		if len(args) != 2 {
			t.Fatalf("descendant probe args = %v", args)
		}
		if err := os.WriteFile(args[1], []byte("ready"), 0o600); err != nil {
			t.Fatalf("record descendant readiness: %v", err)
		}
		// Bound this child even if the worker's process-group cleanup regresses.
		time.Sleep(45 * time.Second)
	default:
		t.Fatalf("unknown worker probe mode %q", args[0])
	}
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
