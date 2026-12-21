package workerlaunch

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

const workerProfile = `
(version 1)
(deny default)
(import "system.sb")
(allow process-fork sysctl-read file-read-metadata)
(allow process-exec (literal (param "SYSENG_PROVIDER")))
(allow file-read*
  (literal (param "SYSENG_PROVIDER"))
  (subpath (param "SYSENG_INPUT"))
  (subpath (param "SYSENG_SCRATCH")))
(allow file-map-executable (literal (param "SYSENG_PROVIDER")))
(deny file-write* file-link)
(allow file-write* (subpath (param "SYSENG_SCRATCH")))
(deny network*)
`

type workerDirectory struct {
	path  string
	entry os.FileInfo
}

// WorkerScratchGrant carries one trusted broker assignment. It is consumed by one launch attempt.
type WorkerScratchGrant struct {
	scratch workerDirectory
	input   workerDirectory
	used    *atomic.Bool // Copies of one assignment share the same claim.
}

// NewWorkerScratchGrant records private scratch and an optional, disjoint read-only input tree.
func NewWorkerScratchGrant(scratch, input string) (*WorkerScratchGrant, error) {
	scratchDir, err := openWorkerDirectory(scratch)
	if err != nil {
		return nil, fmt.Errorf("record worker scratch: %w", err)
	}
	stat, ok := scratchDir.entry.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) || scratchDir.entry.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("worker scratch must be private and owned by the broker user")
	}
	inputDir := scratchDir
	if input != "" {
		inputDir, err = openWorkerDirectory(input)
		if err != nil {
			return nil, fmt.Errorf("record worker input: %w", err)
		}
		for _, pair := range [][2]workerDirectory{{inputDir, scratchDir}, {scratchDir, inputDir}} {
			overlap, err := withinWorkerDirectory(pair[0], pair[1])
			if err != nil {
				return nil, fmt.Errorf("check disjoint worker directories: %w", err)
			}
			if overlap {
				return nil, errors.New("worker input and scratch must be disjoint")
			}
		}
	}
	return &WorkerScratchGrant{scratch: scratchDir, input: inputDir, used: new(atomic.Bool)}, nil
}

func openWorkerDirectory(path string) (workerDirectory, error) {
	if !filepath.IsAbs(path) {
		return workerDirectory{}, errors.New("worker requires an absolute directory")
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return workerDirectory{}, err
	}
	info, err := os.Lstat(canonical)
	if err != nil {
		return workerDirectory{}, err
	}
	if !info.IsDir() || canonical == "/" {
		return workerDirectory{}, errors.New("worker scope must be a directory below the filesystem root")
	}
	return workerDirectory{path: canonical, entry: info}, nil
}

func withinWorkerDirectory(parent, child workerDirectory) (bool, error) {
	for {
		if os.SameFile(parent.entry, child.entry) {
			return true, nil
		}
		next := filepath.Dir(child.path)
		if next == child.path {
			return false, nil
		}
		info, err := os.Lstat(next)
		if err != nil {
			return false, err
		}
		child = workerDirectory{path: next, entry: info}
	}
}

func (directory workerDirectory) unchanged() bool {
	current, err := os.Lstat(directory.path)
	return err == nil && current.IsDir() && os.SameFile(current, directory.entry)
}

type WorkerLaunch struct {
	Executable string
	SHA256     string
	Args       []string
	Grant      *WorkerScratchGrant
	Stdout     io.Writer
	Stderr     io.Writer
}

type RunningWorker struct {
	pid              int
	command          *exec.Cmd
	imageDir         string
	exitQueue        int
	leaderExited     bool
	stopCancellation func() bool
	cancellation     <-chan workerCancellation
	waited           atomic.Bool
}

type workerCancellation struct {
	cause     error
	signalErr error
}

func (worker *RunningWorker) PID() int {
	return worker.pid
}

func (worker *RunningWorker) Wait() error {
	if !worker.waited.CompareAndSwap(false, true) {
		return errors.New("worker has already been waited on")
	}
	var observeErr error
	if !worker.leaderExited {
		observeErr = observeWorkerExit(worker.exitQueue)
	}
	// The exit event leaves the leader unreaped. Finish all group signals before Wait releases its PID.
	var result workerCancellation
	if worker.stopCancellation() {
		result.signalErr = signalWorkerGroup(worker.pid, syscall.SIGKILL)
	} else {
		result = <-worker.cancellation
	}
	exitErr := worker.command.Wait()
	drainErr := waitForWorkerGroup(worker.pid, 2*time.Second)
	// Darwin can refuse to signal a group containing only its zombie leader.
	if errors.Is(result.signalErr, syscall.EPERM) && drainErr == nil {
		result.signalErr = nil
	}
	return errors.Join(observeErr, result.cause, result.signalErr, exitErr, drainErr, syscall.Close(worker.exitQueue), os.RemoveAll(worker.imageDir))
}

func observeWorkerExit(queue int) error {
	var event [1]syscall.Kevent_t
	for {
		count, err := syscall.Kevent(queue, nil, event[:], nil)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if err != nil {
			return fmt.Errorf("observe worker leader exit: %w", err)
		}
		if count != 1 || event[0].Flags&syscall.EV_ERROR != 0 || event[0].Fflags&syscall.NOTE_EXIT == 0 {
			return errors.New("missing worker leader exit event")
		}
		return nil
	}
}

// StartWorker applies the macOS policy before the verified provider image can execute.
func StartWorker(ctx context.Context, launch WorkerLaunch) (*RunningWorker, error) {
	if ctx == nil {
		return nil, errors.New("worker requires a context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	grant := launch.Grant
	if grant == nil || grant.scratch.entry == nil {
		return nil, errors.New("worker requires a scratch grant")
	}
	// A refused executable still consumes this launch attempt.
	if !grant.used.CompareAndSwap(false, true) {
		return nil, errors.New("worker scratch grant has already been used")
	}
	image, err := stageWorkerImage(filepath.Dir(grant.scratch.path), launch.Executable, launch.SHA256)
	if err != nil {
		return nil, err
	}
	imageDir := filepath.Dir(image)
	if !grant.scratch.unchanged() || !grant.input.unchanged() {
		return nil, errors.Join(errors.New("worker grant directory changed before launch"), os.RemoveAll(imageDir))
	}

	args := []string{"-p", workerProfile, "-D", "SYSENG_PROVIDER=" + image,
		"-D", "SYSENG_INPUT=" + grant.input.path, "-D", "SYSENG_SCRATCH=" + grant.scratch.path, image}
	command := exec.Command("/usr/bin/sandbox-exec", append(args, launch.Args...)...)
	command.Dir = grant.scratch.path
	command.Env = []string{"HOME=" + grant.scratch.path, "TMPDIR=" + grant.scratch.path}
	command.Stdout, command.Stderr = launch.Stdout, launch.Stderr
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.WaitDelay = 2 * time.Second

	syscall.ForkLock.Lock()
	queue, err := syscall.Kqueue()
	if err == nil {
		syscall.CloseOnExec(queue)
	}
	syscall.ForkLock.Unlock()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open worker exit queue: %w", err), os.RemoveAll(imageDir))
	}
	if err := ctx.Err(); err != nil {
		return nil, errors.Join(err, syscall.Close(queue), os.RemoveAll(imageDir))
	}
	if err := command.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("start scoped worker: %w", err), syscall.Close(queue), os.RemoveAll(imageDir))
	}
	pid := command.Process.Pid
	note := syscall.Kevent_t{
		Ident: uint64(pid), Filter: syscall.EVFILT_PROC,
		Flags: syscall.EV_ADD | syscall.EV_ONESHOT, Fflags: syscall.NOTE_EXIT,
	}
	_, watchErr := syscall.Kevent(queue, []syscall.Kevent_t{note}, nil, nil)
	exited := errors.Is(watchErr, syscall.ESRCH)
	if watchErr != nil && !exited {
		return nil, errors.Join(fmt.Errorf("register worker exit watch: %w", watchErr),
			signalWorkerGroup(pid, syscall.SIGKILL), command.Wait(), syscall.Close(queue), os.RemoveAll(imageDir))
	}
	cancellation := make(chan workerCancellation, 1)
	stop := context.AfterFunc(ctx, func() {
		cancellation <- workerCancellation{cause: ctx.Err(), signalErr: cancelWorkerGroup(command.Process)}
	})
	return &RunningWorker{
		pid: pid, command: command, imageDir: imageDir, exitQueue: queue,
		leaderExited: exited, stopCancellation: stop, cancellation: cancellation,
	}, nil
}

func stageWorkerImage(parent, executable, expectedSHA256 string) (path string, err error) {
	if !filepath.IsAbs(executable) {
		return "", errors.New("worker executable path must be absolute")
	}
	pin, err := hex.DecodeString(expectedSHA256)
	if err != nil || len(pin) != sha256.Size {
		return "", errors.New("worker executable pin must be a SHA-256 hex digest")
	}
	canonical, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", fmt.Errorf("resolve worker executable: %w", err)
	}
	source, err := os.OpenFile(canonical, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", fmt.Errorf("open worker executable: %w", err)
	}
	defer source.Close()
	info, err := source.Stat()
	if err != nil {
		return "", fmt.Errorf("inspect worker executable: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return "", errors.New("worker executable must be a regular executable file")
	}

	// Launch the broker's private copy of the bytes hashed here.
	dir, err := os.MkdirTemp(parent, ".syseng-worker-image-")
	if err != nil {
		return "", fmt.Errorf("create private worker image directory: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(dir))
		}
	}()
	canonicalDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("resolve private worker image directory: %w", err)
	}
	path = filepath.Join(canonicalDir, "provider")
	image, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o500)
	if err != nil {
		return "", fmt.Errorf("stage worker executable: %w", err)
	}
	digest := sha256.New()
	_, err = io.Copy(io.MultiWriter(image, digest), source)
	if err := errors.Join(err, image.Close()); err != nil {
		return "", fmt.Errorf("copy worker executable: %w", err)
	}
	if !bytes.Equal(digest.Sum(nil), pin) {
		return "", errors.New("worker executable SHA-256 does not match its pin")
	}
	return path, nil
}

func cancelWorkerGroup(process *os.Process) error {
	pid := process.Pid
	if signalWorkerGroup(pid, syscall.SIGTERM) == nil && waitForWorkerGroup(pid, 500*time.Millisecond) == nil {
		return nil
	}
	if err := signalWorkerGroup(pid, syscall.SIGKILL); err != nil {
		return errors.Join(err, process.Kill())
	}
	return nil
}

func signalWorkerGroup(pgid int, signal syscall.Signal) error {
	err := syscall.Kill(-pgid, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("signal worker process group: %w", err)
	}
	return nil
}

func waitForWorkerGroup(pgid int, limit time.Duration) error {
	deadline := time.Now().Add(limit)
	for {
		err := syscall.Kill(-pgid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		// Darwin can report EPERM for an exiting member before the group disappears.
		if err != nil && !errors.Is(err, syscall.EPERM) {
			return fmt.Errorf("check worker process group: %w", err)
		}
		if !time.Now().Before(deadline) {
			return errors.Join(errors.New("worker process group did not drain"), err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
