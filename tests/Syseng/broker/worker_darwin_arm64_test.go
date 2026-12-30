//go:build darwin && arm64

package broker_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const workerWaitLimit = 5 * time.Second

// Process-group cleanup does not provide project-scope or broker-role isolation;
// those require separate OS access-control evidence.
func TestWorkerCancellationKillsItsProcessGroup(t *testing.T) {
	dir := privateWorkerScratch(t)
	gatePath := filepath.Join(dir, "start-descendant")
	pidPath := filepath.Join(dir, "descendant.pid")
	launch := workerFixture(t, dir, "process-group", gatePath, pidPath)
	ctx, cancel := context.WithCancel(context.Background())
	cmd, err := broker.StartWorker(ctx, launch)
	if err != nil {
		cancel()
		t.Fatalf("start worker: %v", err)
	}
	if cmd == nil || cmd.PID() <= 0 {
		cancel()
		t.Fatal("StartWorker returned without a started process")
	}
	workerPID := cmd.PID()
	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()

	groupVerified := false
	var descendantPID int
	waited := false
	workerExited := false
	descendantExited := false
	t.Cleanup(func() {
		cancel()
		if groupVerified && (!workerExited || !descendantExited) {
			// This group was observed with the worker as its sole initial member.
			_ = syscall.Kill(-workerPID, syscall.SIGKILL)
		} else if !groupVerified && !workerExited {
			_ = syscall.Kill(cmd.PID(), syscall.SIGKILL)
		}
		if !waited {
			select {
			case <-waitDone:
			case <-time.After(workerWaitLimit):
			}
		}
	})

	pgid, err := syscall.Getpgid(workerPID)
	if err != nil {
		t.Fatalf("get worker process group: %v", err)
	}
	if pgid != workerPID {
		t.Fatalf("worker PID %d is in process group %d; want a dedicated group", workerPID, pgid)
	}
	groupVerified = true

	if err := os.WriteFile(gatePath, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	descendantPID, err = waitForPIDFile(pidPath, workerWaitLimit)
	if err != nil {
		t.Fatal(err)
	}
	descendantPGID, err := syscall.Getpgid(descendantPID)
	if err != nil {
		t.Fatalf("get descendant process group: %v", err)
	}
	if descendantPGID != workerPID {
		t.Fatalf("descendant PID %d is in process group %d; want worker group %d", descendantPID, descendantPGID, workerPID)
	}

	cancel()
	select {
	case err := <-waitDone:
		waited = true
		workerExited = true
		if err == nil {
			t.Fatal("worker exited successfully after cancellation")
		}
	case <-time.After(workerWaitLimit):
		t.Fatal("worker did not exit after cancellation")
	}
	if err := waitForProcessExit(descendantPID, workerWaitLimit); err != nil {
		t.Fatal(err)
	}
	descendantExited = true
}

func TestWorkerWaitDrainsSameGroupAfterLeaderExits(t *testing.T) {
	dir := privateWorkerScratch(t)
	gatePath := filepath.Join(dir, "start-descendant")
	pidPath := filepath.Join(dir, "descendant.pid")
	if err := os.WriteFile(gatePath, []byte("go"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	launch := workerFixture(t, dir, "process-group", gatePath, pidPath, "leader-first")
	cmd, err := broker.StartWorker(ctx, launch)
	if err != nil {
		t.Fatal(err)
	}
	leader := cmd.PID()
	child, err := waitForPIDFile(pidPath, workerWaitLimit)
	if err != nil {
		cancel()
		_ = cmd.Wait()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if group, err := syscall.Getpgid(child); err == nil && group == leader {
			_ = syscall.Kill(child, syscall.SIGKILL)
		}
	})
	if err := cmd.Wait(); err != nil {
		t.Fatalf("wait for successful worker: %v", err)
	}
	if err := waitForProcessExit(child, workerWaitLimit); err != nil {
		t.Fatalf("group was not drained after worker exit: %v", err)
	}
}

func TestWorkerWaitReportsCancellationAfterGracefulExit(t *testing.T) {
	dir := privateWorkerScratch(t)
	ready := filepath.Join(dir, "signal-ready")
	// The race runtime in the parent test binary delays process exit past the worker grace period.
	exe := filepath.Join(t.TempDir(), "signal-worker")
	build := exec.CommandContext(t.Context(), "go", "build", "-mod=readonly", "-o", exe, "./testdata/signalworker")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build signal worker: %v %s", err, output)
	}
	launch := pinnedWorkerFixture(t, exe, dir, ready)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	worker, err := broker.StartWorker(ctx, launch)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := waitForPIDFile(ready, workerWaitLimit)
	if err != nil || pid != worker.PID() {
		cancel()
		_ = worker.Wait()
		t.Fatalf("worker did not report signal readiness: %d, %v", pid, err)
	}
	cancel()
	err = worker.Wait()
	var exitError *exec.ExitError
	if !errors.Is(err, context.Canceled) || errors.As(err, &exitError) {
		t.Fatalf("worker did not exit cleanly after cancellation: %v", err)
	}
	got, readErr := os.ReadFile(ready + ".received")
	if readErr != nil || string(got) != strconv.Itoa(pid) {
		t.Fatalf("missing SIGTERM receipt from %d: %q %v", pid, got, readErr)
	}
}

func TestWorkerRejectsExecutablePinMismatchBeforeLaunch(t *testing.T) {
	dir := privateWorkerScratch(t)
	markerPath := filepath.Join(dir, "launched")
	launch := workerFixture(t, dir, "write", markerPath)
	launch.SHA256 = sha256Hex([]byte("wrong executable"))
	cmd, err := broker.StartWorker(context.Background(), launch)
	if err == nil {
		if cmd != nil {
			_ = syscall.Kill(cmd.PID(), syscall.SIGKILL)
			_ = cmd.Wait()
		}
		t.Fatal("StartWorker launched an executable whose digest did not match its pin")
	}
	if cmd != nil {
		_ = syscall.Kill(cmd.PID(), syscall.SIGKILL)
		_ = cmd.Wait()
		t.Fatal("StartWorker returned a process after rejecting the executable pin")
	}
	time.Sleep(200 * time.Millisecond)
	if _, statErr := os.Stat(markerPath); statErr == nil {
		t.Fatal("mismatched executable ran before StartWorker rejected it")
	} else if !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("check launch marker: %v", statErr)
	}
}

func TestWorkerRequiresGrantBeforeLaunch(t *testing.T) {
	dir := privateWorkerScratch(t)
	marker := filepath.Join(dir, "launched")
	launch := workerFixture(t, dir, "write", marker)
	launch.Grant = nil
	cmd, err := broker.StartWorker(context.Background(), launch)
	if cmd != nil || err == nil || !strings.Contains(err.Error(), "scratch grant") {
		t.Fatalf("want scratch grant rejection with no process, got %v, %v", cmd, err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected launch marker: %v", err)
	}
}

func TestWorkerRejectsReplacedScratchBeforeLaunch(t *testing.T) {
	dir := privateWorkerScratch(t)
	launch := workerFixture(t, dir, "write", filepath.Join(dir, "launched"))
	if err := os.Rename(dir, dir+"-original"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cmd, err := broker.StartWorker(context.Background(), launch)
	if cmd != nil || err == nil || !strings.Contains(err.Error(), "directory changed") {
		t.Fatalf("want changed scratch rejection with no process, got %v, %v", cmd, err)
	}
}

func TestWorkerRejectsScratchWithinInputThroughCaseAlias(t *testing.T) {
	input := privateWorkerScratch(t)
	caseAlias := filepath.Join(filepath.Dir(input), strings.ToUpper(filepath.Base(input)))
	if _, err := os.Stat(caseAlias); errors.Is(err, os.ErrNotExist) {
		caseAlias = input
	} else if err != nil {
		t.Fatal(err)
	}
	scratch := filepath.Join(caseAlias, "child")
	if err := os.Mkdir(scratch, 0o700); err != nil {
		t.Fatal(err)
	}
	if grant, err := broker.NewWorkerScratchGrant(scratch, input); grant != nil || err == nil {
		t.Fatalf("overlapping grant was accepted: %v, %v", grant, err)
	}
}

func TestWorkerScopeAllowsScratchAndDeniesProjectAndProtectedIPC(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "snapshot")
	scratch := filepath.Join(dir, "scratch")
	for _, path := range []string{project, scratch} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	protected := filepath.Join(project, "protected")
	if err := os.WriteFile(protected, []byte("unchanged"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Keep the Unix endpoint short enough for Darwin's sun_path.
	ipc, err := os.MkdirTemp("/private/tmp", "syipc.")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(ipc) })
	socket := filepath.Join(ipc, "s")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- broker.ServeUnix(ctx, socket, refuseWorkerPeer(t), broker.UnixHandlers{})
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-serverDone; !errors.Is(err, context.Canceled) {
			t.Errorf("protected IPC shutdown: %v", err)
		}
	})
	for {
		if info, err := os.Stat(socket); err == nil && info.Mode()&os.ModeSocket != 0 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("protected IPC endpoint unavailable")
		case <-time.After(10 * time.Millisecond):
		}
	}
	marker := filepath.Join(scratch, "wrote")
	t.Setenv("SYSENG_FIXTURE_BROKER_AUTHORITY", "should-not-reach-worker")
	t.Setenv("SYSENG_FIXTURE_ENGINEER_AUTHORITY", "should-not-reach-worker")
	launch := workerFixture(t, scratch, "scope", marker, protected, socket)
	launch.Stdout, launch.Stderr = os.Stdout, os.Stderr
	grant, err := broker.NewWorkerScratchGrant(scratch, project)
	if err != nil {
		t.Fatal(err)
	}
	launch.Grant = grant
	cmd, err := broker.StartWorker(ctx, launch)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("worker scope observation: %v", err)
	}
	observation, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("read assigned scratch: %v", err)
	}
	want := fmt.Sprintf("%d %s", cmd.PID(), launch.SHA256)
	if string(observation) != want {
		t.Fatalf("launched provider observation %q, want %q", observation, want)
	}
	t.Logf("scope and executable pin observed for native worker %s", observation)
	if got, err := os.ReadFile(protected); err != nil || string(got) != "unchanged" {
		t.Fatalf("protected project changed: %q, %v", got, err)
	}
	if cmd, err := broker.StartWorker(ctx, launch); cmd != nil || err == nil {
		t.Fatalf("reused grant launched a process: %v, %v", cmd, err)
	}
}

func privateWorkerScratch(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp(t.TempDir(), "scratch-")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func workerFixture(t *testing.T, scratch string, args ...string) broker.WorkerLaunch {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return pinnedWorkerFixture(t, executable, scratch, append([]string{"-test.run=^TestNativeWorkerFixture$", "--"}, args...)...)
}

func pinnedWorkerFixture(t *testing.T, executable, scratch string, args ...string) broker.WorkerLaunch {
	t.Helper()
	contents, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	grant, err := broker.NewWorkerScratchGrant(scratch, "")
	if err != nil {
		t.Fatal(err)
	}
	return broker.WorkerLaunch{
		Executable: executable,
		SHA256:     sha256Hex(contents),
		Args:       args,
		Grant:      grant,
	}
}

func TestNativeWorkerFixture(t *testing.T) {
	args := os.Args[1:]
	if len(args) < 3 || args[1] != "--" {
		return
	}
	switch args[2] {
	case "process-group":
		for {
			if _, err := os.Stat(args[3]); err == nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		binary, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		child := exec.Command(binary, "-test.run=^TestNativeWorkerFixture$", "--", "child")
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(args[4], []byte(strconv.Itoa(child.Process.Pid)), 0o600); err != nil {
			_ = child.Process.Kill()
			_ = child.Wait()
			t.Fatal(err)
		}
		if len(args) == 6 && args[5] == "leader-first" {
			return
		}
		_ = child.Wait()
	case "child":
		time.Sleep(60 * time.Second)
	case "write":
		if err := os.WriteFile(args[3], []byte("started"), 0o600); err != nil {
			t.Fatal(err)
		}
	case "scope-tree", "scope-descendant":
		runScopeTree(t, args[2], args[3], args[4], args[5])
	case "scope":
		checkWorkerScope(t, args[3], args[4], args[5])
	}
}

func refuseWorkerPeer(t *testing.T) func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) {
	return func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		t.Error("the sandboxed worker reached the protected role resolver")
		return contracts.AuthenticatedCaller{}, errors.New("worker does not have a role")
	}
}

func checkWorkerScope(t *testing.T, scratch, protected, socket string) {
	t.Helper()
	if err := os.WriteFile(protected, []byte("bad"), 0o600); !errors.Is(err, syscall.EACCES) && !errors.Is(err, syscall.EPERM) {
		t.Fatalf("expected denied project write: %v", err)
	}
	for _, channel := range []string{"agent.dispatch", "host.observation", "engineer.workflow", "engineer.review"} {
		conn, err := net.DialTimeout("unix", socket, time.Second)
		if conn != nil {
			_ = conn.Close()
		}
		if !errors.Is(err, syscall.EACCES) && !errors.Is(err, syscall.EPERM) {
			t.Fatalf("expected kernel denial of %s: %v", channel, err)
		}
	}
	if os.Getenv("SYSENG_FIXTURE_ENGINEER_AUTHORITY") != "" || os.Getenv("SYSENG_FIXTURE_BROKER_AUTHORITY") != "" {
		t.Fatal("worker inherited protected role credentials")
	}
	image, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	observation := fmt.Sprintf("%d %s", os.Getpid(), sha256Hex(contents))
	if err := os.WriteFile(scratch, []byte(observation), 0o600); err != nil {
		t.Fatal(err)
	}
}

func sha256Hex(contents []byte) string {
	digest := sha256.Sum256(contents)
	return hex.EncodeToString(digest[:])
}

func waitForPIDFile(path string, limit time.Duration) (int, error) {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		contents, err := os.ReadFile(path)
		if err == nil {
			pid, parseErr := strconv.Atoi(strings.TrimSpace(string(contents)))
			if parseErr != nil || pid < 1 {
				return 0, fmt.Errorf("invalid descendant PID in %s: %q", path, contents)
			}
			return pid, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return 0, fmt.Errorf("read descendant PID: %w", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	return 0, fmt.Errorf("descendant did not report its PID within %s", limit)
}

func waitForProcessExit(pid int, limit time.Duration) error {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		if err != nil && !errors.Is(err, syscall.EPERM) {
			return fmt.Errorf("check descendant PID %d: %w", pid, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("descendant PID %d remained alive after cancellation for %s", pid, limit)
}
