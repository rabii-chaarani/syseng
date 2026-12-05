package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type processList struct {
	Assigned uint32
	InList   uint32
	IDs      [8]uintptr
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func child(executable, directory string) {
	command := exec.Command(executable, "descendant", directory)
	must(command.Start())
	defer command.Process.Kill()
	must(writeMarker(directory, "pid", strconv.Itoa(command.Process.Pid)))
	must(command.Wait())
}

func writeMarker(directory, name, value string) error {
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path+".pending", []byte(value), 0600); err != nil {
		return err
	}
	return os.Rename(path+".pending", path)
}

func awaitMarker(directory, name string) string {
	deadline := time.Now().Add(5 * time.Second)
	for {
		raw, err := os.ReadFile(filepath.Join(directory, name))
		if err == nil {
			return string(raw)
		}
		if !errors.Is(err, os.ErrNotExist) || time.Now().After(deadline) {
			panic(fmt.Errorf("marker %s: %w", name, err))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func waitFor(handle windows.Handle, timeout uint32, want uint32) {
	status, err := windows.WaitForSingleObject(handle, timeout)
	must(err)
	if status != want {
		panic(fmt.Sprintf("wait result %#x, want %#x", status, want))
	}
}

type fixture struct {
	job        windows.Handle
	worker     windows.ProcessInformation
	descendant windows.Handle
	assigned   bool
}

func membersOf(job windows.Handle) (processList, error) {
	var members processList
	err := windows.QueryInformationJobObject(job, windows.JobObjectBasicProcessIdList,
		uintptr(unsafe.Pointer(&members)), uint32(unsafe.Sizeof(members)), nil)
	return members, err
}

func waitUntilEmpty(job windows.Handle) error {
	deadline := time.Now().Add(5 * time.Second)
	for {
		members, err := membersOf(job)
		if err != nil {
			return err
		}
		if members.Assigned == 0 && members.InList == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("job still has %d assigned processes", members.Assigned)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func waitTerminated(handle windows.Handle) error {
	status, err := windows.WaitForSingleObject(handle, 5000)
	if err != nil {
		return err
	}
	if status != windows.WAIT_OBJECT_0 {
		return fmt.Errorf("process was not observed terminated: wait result %#x", status)
	}
	return nil
}

func (f *fixture) cleanup(directory string) error {
	var cleanup error
	if f.job != 0 {
		if f.assigned {
			cleanup = errors.Join(cleanup, windows.TerminateJobObject(f.job, 1), waitUntilEmpty(f.job))
		} else if f.worker.Process != 0 {
			// The exact suspended fixture-owned handle is the only direct fallback.
			cleanup = errors.Join(cleanup, windows.TerminateProcess(f.worker.Process, 1))
		}
		cleanup = errors.Join(cleanup, windows.CloseHandle(f.job))
	}
	for _, process := range []windows.Handle{f.worker.Process, f.descendant} {
		if process != 0 {
			cleanup = errors.Join(cleanup, waitTerminated(process), windows.CloseHandle(process))
		}
	}
	if f.worker.Thread != 0 {
		cleanup = errors.Join(cleanup, windows.CloseHandle(f.worker.Thread))
	}
	return errors.Join(cleanup, os.RemoveAll(directory))
}

func observeCleanup(executable string) (observed map[string]any) {
	runnerTemp := os.Getenv("RUNNER_TEMP")
	if runnerTemp == "" {
		panic("RUNNER_TEMP is required for the disposable fixture")
	}
	directory, err := os.MkdirTemp(runnerTemp, "syseng-job-probe-")
	must(err)
	var f fixture
	defer func() {
		primary := recover()
		cleanup := f.cleanup(directory)
		if primary != nil || cleanup != nil {
			panic(fmt.Errorf("probe failure: %v; cleanup failure: %v", primary, cleanup))
		}
	}()

	f.job, err = windows.CreateJobObject(nil, nil)
	must(err)
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(f.job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	must(err)

	binary, err := windows.UTF16PtrFromString(executable)
	must(err)
	args, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{executable, "worker", directory}))
	must(err)
	start := windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfo{}))}
	must(windows.CreateProcess(binary, args, nil, nil, false, windows.CREATE_SUSPENDED, nil, nil, &start, &f.worker))

	if err := windows.AssignProcessToJobObject(f.job, f.worker.Process); err != nil {
		panic(fmt.Errorf("assign worker before its first instruction: %w", err))
	}
	f.assigned = true
	started := time.Now()
	previous, err := windows.ResumeThread(f.worker.Thread)
	must(err)
	if previous != 1 {
		panic(fmt.Sprintf("unexpected initial suspend count: %d", previous))
	}

	pid, err := strconv.ParseUint(awaitMarker(directory, "pid"), 10, 32)
	must(err)
	f.descendant, err = windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	must(err)
	if awaitMarker(directory, "ready") != "running" {
		panic("descendant did not report that its payload ran")
	}

	members, err := membersOf(f.job)
	must(err)
	if members.Assigned != 2 || members.InList != 2 ||
		!slices.Contains(members.IDs[:members.InList], uintptr(f.worker.ProcessId)) ||
		!slices.Contains(members.IDs[:members.InList], uintptr(pid)) {
		panic(fmt.Sprintf("job did not contain exactly the observed process tree: %+v", members))
	}
	waitFor(f.worker.Process, 0, uint32(windows.WAIT_TIMEOUT))
	waitFor(f.descendant, 0, uint32(windows.WAIT_TIMEOUT))

	must(windows.CloseHandle(f.job))
	f.job = 0
	must(waitTerminated(f.worker.Process))
	must(waitTerminated(f.descendant))
	elapsed := time.Since(started)
	if elapsed >= 20*time.Second {
		panic(fmt.Sprintf("process termination observed outside the bounded proof window: %s", elapsed))
	}
	return map[string]any{
		"worker": f.worker.ProcessId, "descendant": pid, "membersBeforeClose": members.IDs[:members.InList],
		"waitBeforeClose": "both still running", "waitAfterClose": "both terminated",
		"elapsedMilliseconds": elapsed.Milliseconds(),
	}
}

func main() {
	executable, err := os.Executable()
	must(err)
	if len(os.Args) != 3 {
		must(json.NewEncoder(os.Stdout).Encode(observeCleanup(executable)))
		return
	}
	switch os.Args[1] {
	case "worker":
		child(executable, os.Args[2])
	case "descendant":
		must(writeMarker(os.Args[2], "ready", "running"))
		time.Sleep(2 * time.Minute)
	default:
		panic("unexpected probe argument")
	}
}
