//go:build darwin && arm64

package repositoryAdapter_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const (
	uc05GitWrapperName      = "syseng-uc05-git-wrapper"
	uc05ProbeReportMarker   = "UC05_PROTECTION_REPORT="
	uc05GitBarrierDelay     = 30 * time.Second
	uc05ProbeOuterLimit     = 75 * time.Second
	uc05ProbeInnerLimit     = 60 * time.Second
	uc05ProbeWaitDelay      = 2 * time.Second
	uc05ProtectionTestMatch = "^TestUC05MaterializeModelInputProductionAcceptance$"
)

func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == uc05GitWrapperName {
		config, ok, err := readUC05GitBarrier(os.Args[0])
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "invalid UC05 Git wrapper configuration: %v\n", err)
			os.Exit(2)
		}
		os.Exit(runUC05GitBarrier(os.Args[1:], config))
	}
	os.Exit(m.Run())
}

func runUC05PrivateMode(t *testing.T, args []string) {
	t.Helper()
	if len(args) == 0 {
		t.Fatal("UC05 private test mode is missing")
	}
	switch args[0] {
	case "supervisor":
		runUC05Supervisor(t, args[1:])
	case "protection-parent":
		if len(args) != 1 {
			t.Fatalf("protection parent args = %v", args)
		}
		runUC05ProtectionParent(t)
	case "sandbox-worker":
		runUC05SandboxWorker(t, args[1:])
	default:
		t.Fatalf("unknown UC05 private test mode %q", args[0])
	}
}

func runUC05NativeProtectionSupervisor(t *testing.T, inputRoot, outputRoot string, scope contracts.EvidenceScope) (string, error) {
	t.Helper()
	deadline := time.Now().Add(uc05ProbeOuterLimit)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	inputRoot, err := canonicalUC05Path(inputRoot)
	if err != nil {
		return "", fmt.Errorf("canonicalize input root: %w", err)
	}
	outputRoot, err = canonicalUC05Path(outputRoot)
	if err != nil {
		return "", fmt.Errorf("canonicalize output root: %w", err)
	}
	testBinary, err := os.Executable()
	if err != nil {
		return "", err
	}
	testBinary, err = canonicalUC05Path(testBinary)
	if err != nil {
		return "", fmt.Errorf("canonicalize test executable: %w", err)
	}
	stdoutPath := filepath.Join(outputRoot, "protection-supervisor.stdout")
	stderrPath := filepath.Join(outputRoot, "protection-supervisor.stderr")
	stdoutFile, err := os.OpenFile(stdoutPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	stderrFile, err := os.OpenFile(stderrPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		_ = stdoutFile.Close()
		return "", err
	}
	cmd := exec.CommandContext(ctx, testBinary, "-test.run="+uc05ProtectionTestMatch, "-test.v", "--",
		"supervisor", strconv.FormatInt(deadline.UnixNano(), 10), inputRoot, outputRoot, scope.ProjectId, scope.SnapshotId)
	cmd.Dir = outputRoot
	cmd.Stdout, cmd.Stderr = stdoutFile, stderrFile
	cmd.WaitDelay = uc05ProbeWaitDelay
	setUC05ProcessGroup(cmd)
	runErr := cmd.Run()
	closeErr := errors.Join(stdoutFile.Close(), stderrFile.Close())
	stdout, stdoutErr := os.ReadFile(stdoutPath)
	stderr, stderrErr := os.ReadFile(stderrPath)
	if err := errors.Join(closeErr, stdoutErr, stderrErr); err != nil {
		return "", err
	}
	if runErr != nil {
		return "", fmt.Errorf("native protection supervisor failed: %w\nstdout=%s\nstderr=%s", runErr, stdout, stderr)
	}
	for _, line := range strings.Split(string(stdout), "\n") {
		if _, report, ok := strings.Cut(line, uc05ProbeReportMarker); ok {
			return strings.TrimSpace(report), nil
		}
	}
	return "", fmt.Errorf("native protection supervisor omitted its report\nstdout=%s\nstderr=%s", stdout, stderr)
}

func runUC05Supervisor(t *testing.T, args []string) {
	t.Helper()
	if len(args) != 5 {
		t.Fatalf("protection supervisor args = %v", args)
	}
	deadlineNanos, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		t.Fatalf("invalid protection deadline %q: %v", args[0], err)
	}
	deadline := time.Unix(0, deadlineNanos)
	ctx, cancel := context.WithDeadline(t.Context(), deadline)
	defer cancel()
	scope := contracts.EvidenceScope{ProjectId: args[3], SnapshotId: args[4]}
	report, err := runUC05NativeProtectionProbe(ctx, t, args[1], args[2], scope)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(uc05ProbeReportMarker + report)
}

func runUC05NativeProtectionProbe(ctx context.Context, t *testing.T, inputRoot, outputRoot string, scope contracts.EvidenceScope) (string, error) {
	t.Helper()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	inputRoot, err := canonicalUC05Path(inputRoot)
	if err != nil {
		return "", fmt.Errorf("canonicalize materialized input root: %w", err)
	}
	outputRoot, err = canonicalUC05Path(outputRoot)
	if err != nil {
		return "", fmt.Errorf("canonicalize protection output root: %w", err)
	}
	if err := os.MkdirAll(outputRoot, 0o700); err != nil {
		return "", err
	}
	policyInput := filepath.Join(outputRoot, "writable-calibration-input")
	if err := copyUC05Tree(ctx, inputRoot, policyInput); err != nil {
		return "", fmt.Errorf("copy materialized input for calibration: %w", err)
	}
	if err := makeUC05TreeWritable(ctx, policyInput); err != nil {
		return "", fmt.Errorf("make policy calibration copy writable: %w", err)
	}
	calibrationFile := filepath.Join(policyInput, "write-calibration")
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.WriteFile(calibrationFile, []byte("write allowed"), 0o600); err != nil {
		return "", err
	}
	if err := os.Remove(calibrationFile); err != nil {
		return "", err
	}
	workerScratch := filepath.Join(outputRoot, "worker-scratch")
	if err := os.Mkdir(workerScratch, 0o700); err != nil {
		return "", err
	}
	movedInput := filepath.Join(workerScratch, "renamed-input")
	if err := os.Rename(policyInput, movedInput); err != nil {
		return "", fmt.Errorf("calibrate writable input rename: %w", err)
	}
	if err := os.Rename(movedInput, policyInput); err != nil {
		return "", fmt.Errorf("restore writable input after rename calibration: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	watchFlags := moduleVnodeFlags | uint32(syscall.NOTE_ATTRIB)
	calibration := filepath.Join(outputRoot, "watch-calibration")
	if err := os.Mkdir(calibration, 0o700); err != nil {
		return "", err
	}
	calibrationWatch := watchModuleVnodes(ctx, t, []string{calibration}, watchFlags)
	canary := filepath.Join(calibration, "created-and-removed")
	if err := os.WriteFile(canary, []byte("temporary probe"), 0o600); err != nil {
		return "", err
	}
	if err := os.Remove(canary); err != nil {
		return "", err
	}
	calibrationEvents := calibrationWatch.events(t, 2)
	calibrationWatch.close()
	if len(calibrationEvents) == 0 {
		return "", errors.New("kqueue did not observe the calibrated transient write")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	beforeMaterialized, err := uc05TreeHashes(ctx, inputRoot)
	if err != nil {
		return "", err
	}
	beforeCopy, err := uc05TreeHashes(ctx, policyInput)
	if err != nil {
		return "", err
	}
	materializedPaths, err := uc05TreeWatchPaths(ctx, inputRoot)
	if err != nil {
		return "", err
	}
	copyPaths, err := uc05TreeWatchPaths(ctx, policyInput)
	if err != nil {
		return "", err
	}
	inputPaths := append(materializedPaths, copyPaths...)
	allPaths := append(inputPaths, workerScratch)
	inputWatch := watchModuleVnodes(ctx, t, allPaths, watchFlags)
	defer inputWatch.close()

	if err := runUC05ProtectionChild(ctx, t, inputRoot, outputRoot, policyInput, scope); err != nil {
		return "", err
	}
	if _, err := os.Stat(movedInput); !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("worker moved its disposable input root: %v", err)
	}
	marker := filepath.Join(workerScratch, "provider-output-writable")
	observation, err := os.ReadFile(marker)
	if err != nil || string(observation) != "scratch=write; input=permission-denied; root-rename=permission-denied" {
		return "", fmt.Errorf("worker observation = %q, %v", observation, err)
	}

	var inputEvents, outputEvents int
	var mutations []string
	for _, event := range inputWatch.events(t, len(inputWatch.opened)) {
		path, ok := inputWatch.opened[event.Ident]
		if !ok {
			mutations = append(mutations, fmt.Sprintf("<unknown vnode %#x flags %#x>", event.Ident, event.Fflags))
			inputEvents++
			continue
		}
		if path == workerScratch {
			outputEvents++
		} else {
			inputEvents++
			mutations = append(mutations, fmt.Sprintf("%s flags %#x", path, event.Fflags))
		}
	}
	if inputEvents != 0 {
		return "", fmt.Errorf("kqueue observed protected input changes: %v", mutations)
	}
	if outputEvents == 0 {
		return "", errors.New("kqueue did not observe the permitted worker scratch write")
	}
	afterMaterialized, err := uc05TreeHashes(ctx, inputRoot)
	if err != nil {
		return "", err
	}
	afterCopy, err := uc05TreeHashes(ctx, policyInput)
	if err != nil {
		return "", err
	}
	if !maps.Equal(beforeMaterialized, afterMaterialized) || !maps.Equal(beforeCopy, afterCopy) {
		return "", fmt.Errorf("protected input hashes changed: before=%v/%v after=%v/%v", beforeMaterialized, beforeCopy, afterMaterialized, afterCopy)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return uc05ProtectionReport(inputEvents, outputEvents)
}

func runUC05ProtectionChild(ctx context.Context, t *testing.T, inputRoot, outputRoot, policyInput string, scope contracts.EvidenceScope) error {
	t.Helper()
	inputRoot, err := canonicalUC05Path(inputRoot)
	if err != nil {
		return fmt.Errorf("canonicalize protection input root: %w", err)
	}
	outputRoot, err = canonicalUC05Path(outputRoot)
	if err != nil {
		return fmt.Errorf("canonicalize protection output root: %w", err)
	}
	policyInput, err = canonicalUC05Path(policyInput)
	if err != nil {
		return fmt.Errorf("canonicalize writable calibration copy: %w", err)
	}
	testBinary, err := os.Executable()
	if err != nil {
		return err
	}
	testBinary, err = canonicalUC05Path(testBinary)
	if err != nil {
		return fmt.Errorf("canonicalize protection child executable: %w", err)
	}
	childCtx, cancel := context.WithTimeout(ctx, uc05ProbeInnerLimit)
	defer cancel()
	stdoutPath := filepath.Join(outputRoot, "protection-parent.stdout")
	stderrPath := filepath.Join(outputRoot, "protection-parent.stderr")
	stdoutFile, err := os.OpenFile(stdoutPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	stderrFile, err := os.OpenFile(stderrPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		_ = stdoutFile.Close()
		return err
	}
	cmd := exec.CommandContext(childCtx, testBinary, "-test.run="+uc05ProtectionTestMatch, "-test.v", "--", "protection-parent")
	cmd.Dir = outputRoot
	env := os.Environ()
	for key, value := range map[string]string{
		"TMPDIR":                     outputRoot,
		"SYSENG_ENABLE_MACOS_WORKER": "1",
		"SYSENG_UC05_POLICY_INPUT":   policyInput,
		"SYSENG_UC05_OUTPUT":         outputRoot,
		"SYSENG_UC05_PROJECT":        scope.ProjectId,
		"SYSENG_UC05_SNAPSHOT":       scope.SnapshotId,
		"SYSENG_UC05_ROOT":           inputRoot,
	} {
		env = uc05SetEnvironment(env, key, value)
	}
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = stdoutFile, stderrFile
	cmd.WaitDelay = uc05ProbeWaitDelay
	runErr := cmd.Run()
	closeErr := errors.Join(stdoutFile.Close(), stderrFile.Close())
	stdout, stdoutErr := os.ReadFile(stdoutPath)
	stderr, stderrErr := os.ReadFile(stderrPath)
	if err := errors.Join(closeErr, stdoutErr, stderrErr); err != nil {
		return err
	}
	if runErr != nil {
		return fmt.Errorf("protection child failed: %w\nstdout=%s\nstderr=%s", runErr, stdout, stderr)
	}
	if !strings.Contains(string(stdout), "UC05_OBSERVED_ADAPTER_LOAD") {
		return fmt.Errorf("real adapter load was outside the protection watch: stdout=%s", stdout)
	}
	return nil
}

func runUC05ProtectionParent(t *testing.T) {
	t.Helper()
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
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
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

func runUC05SandboxWorker(t *testing.T, args []string) {
	t.Helper()
	if len(args) == 0 {
		t.Fatal("sandbox worker probe mode is missing")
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
		child := exec.Command(os.Args[0], "-test.run="+uc05ProtectionTestMatch, "--", "sandbox-worker", "descendant", childReady)
		child.WaitDelay = uc05ProbeWaitDelay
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
		if err := os.WriteFile(pidFile, []byte(strconv.Itoa(child.Process.Pid)), 0o600); err != nil {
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

func copyUC05Tree(ctx context.Context, source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := destination
		if relative != "." {
			target = filepath.Join(destination, relative)
		}
		if entry.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("materialized input contains nonregular path %q", path)
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, contents, 0o600)
	})
}

func makeUC05TreeWritable(ctx context.Context, root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		mode := os.FileMode(0o600)
		if entry.IsDir() {
			mode = 0o700
		}
		return os.Chmod(path, mode)
	})
}

func uc05TreeWatchPaths(ctx context.Context, root string) ([]string, error) {
	root, err := canonicalUC05Path(root)
	if err != nil {
		return nil, err
	}
	paths := []string{root}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if path != root && (entry.IsDir() || entry.Type().IsRegular()) {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(paths) > 1 {
		sort.Strings(paths[1:])
	}
	return paths, nil
}

func uc05TreeHashes(ctx context.Context, root string) (map[string]string, error) {
	root, err := canonicalUC05Path(root)
	if err != nil {
		return nil, err
	}
	hashes := map[string]string{}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(contents)
		hashes[filepath.ToSlash(relative)] = hex.EncodeToString(digest[:])
		return nil
	})
	return hashes, err
}

func uc05ProtectionReport(inputEvents, outputEvents int) (string, error) {
	report, err := json.Marshal(map[string]any{
		"worker_scratch_write":                           true,
		"input_write_denied_with_permission_error":       true,
		"input_root_rename_denied_with_permission_error": true,
		"calibrated_write_and_rename":                    true,
		"calibrated_transient_write_detected":            true,
		"input_mutation_events":                          inputEvents,
		"output_scratch_events":                          outputEvents,
		"input_hashes_unchanged":                         true,
	})
	if err != nil {
		return "", err
	}
	text := strings.ReplaceAll(string(report), ",", ", ")
	return strings.ReplaceAll(text, ":", ": "), nil
}

func uc05SetEnvironment(environment []string, name, value string) []string {
	result := make([]string, 0, len(environment)+1)
	for _, item := range environment {
		key, _, ok := strings.Cut(item, "=")
		if !ok || key != name {
			result = append(result, item)
		}
	}
	return append(result, name+"="+value)
}

func canonicalUC05Path(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	return filepath.Abs(resolved)
}

func setUC05ProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}

func checkUC05Context(ctx context.Context) error {
	if ctx == nil {
		return errors.New("UC05 protection context is required")
	}
	return ctx.Err()
}

func uc05GitReadBarrier(t *testing.T, mode, ready, release string) string {
	t.Helper()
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
	wrapper, err := canonicalUC05Path(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wrapper = filepath.Join(wrapper, uc05GitWrapperName)
	if err := os.WriteFile(wrapper, contents, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(wrapper, 0o700); err != nil {
		t.Fatal(err)
	}
	config, err := json.Marshal(uc05GitBarrierConfig{Mode: mode, Ready: ready, Release: release})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrapper+".uc05.json", config, 0o600); err != nil {
		t.Fatal(err)
	}
	return wrapper
}

type uc05GitBarrierConfig struct {
	Mode, Ready, Release string
}

func readUC05GitBarrier(executable string) (uc05GitBarrierConfig, bool, error) {
	data, err := os.ReadFile(executable + ".uc05.json")
	if errors.Is(err, os.ErrNotExist) {
		return uc05GitBarrierConfig{}, false, nil
	}
	if err != nil {
		return uc05GitBarrierConfig{}, false, err
	}
	var config uc05GitBarrierConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return uc05GitBarrierConfig{}, false, err
	}
	return config, true, nil
}

func runUC05GitBarrier(args []string, config uc05GitBarrierConfig) int {
	if uc05IsBlobRead(args) {
		if config.Ready == "" {
			fmt.Fprintln(os.Stderr, "UC05 Git barrier is missing its ready marker")
			return 2
		}
		if err := os.WriteFile(config.Ready, []byte{}, 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		switch config.Mode {
		case "delay":
			time.Sleep(uc05GitBarrierDelay)
		case "release":
			if config.Release == "" {
				fmt.Fprintln(os.Stderr, "UC05 Git barrier is missing its release marker")
				return 2
			}
			for {
				if _, err := os.Stat(config.Release); err == nil {
					break
				} else if !errors.Is(err, os.ErrNotExist) {
					fmt.Fprintln(os.Stderr, err)
					return 2
				}
				time.Sleep(10 * time.Millisecond)
			}
		default:
			fmt.Fprintf(os.Stderr, "unknown UC05 Git barrier mode %q\n", config.Mode)
			return 2
		}
	}
	argv := append([]string{pinnedGitExecutable}, args...)
	if err := syscall.Exec(pinnedGitExecutable, argv, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 127
	}
	return 0
}

func uc05IsBlobRead(args []string) bool {
	for i := range args {
		if args[i] == "cat-file" && i+1 < len(args) && args[i+1] == "blob" {
			return true
		}
	}
	return false
}
