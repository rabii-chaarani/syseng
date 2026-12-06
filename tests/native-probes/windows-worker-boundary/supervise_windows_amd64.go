package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type processList struct {
	Assigned uint32
	InList   uint32
	IDs      [16]uintptr
}

func waitProcess(handle windows.Handle, timeout uint32) error {
	status, err := windows.WaitForSingleObject(handle, timeout)
	if err != nil || status != windows.WAIT_OBJECT_0 {
		return fmt.Errorf("process wait status=%d error=%v", status, err)
	}
	return nil
}

func emptyJob(job windows.Handle) error {
	deadline := time.Now().Add(5 * time.Second)
	for {
		var members processList
		err := windows.QueryInformationJobObject(job, windows.JobObjectBasicProcessIdList,
			uintptr(unsafe.Pointer(&members)), uint32(unsafe.Sizeof(members)), nil)
		if err != nil {
			return err
		}
		if members.Assigned == 0 && members.InList == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the owned fixture job still has %d members", members.Assigned)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func supervise(executable, transcript string) (exit uint32, result error) {
	executable, err := filepath.Abs(executable)
	if err != nil {
		return 0, err
	}
	dir, err := os.MkdirTemp(filepath.Dir(transcript), "worker-fixture-")
	if err != nil {
		return 0, err
	}
	dirMayBeRemoved := true
	defer func() {
		if dirMayBeRemoved {
			result = errors.Join(result, os.RemoveAll(dir))
		}
	}()
	output, err := os.OpenFile(transcript, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return 0, err
	}
	defer func() { result = errors.Join(result, output.Close()) }()
	emptyInput, err := os.Open("NUL")
	if err != nil {
		return 0, err
	}
	defer func() { result = errors.Join(result, emptyInput.Close()) }()
	for _, handle := range []windows.Handle{windows.Handle(output.Fd()), windows.Handle(emptyInput.Fd())} {
		if err := windows.SetHandleInformation(handle, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
			return 0, err
		}
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	defer func() { result = errors.Join(result, windows.CloseHandle(job)) }()
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return 0, err
	}

	program, err := windows.UTF16PtrFromString(executable)
	if err != nil {
		return 0, err
	}
	args, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{
		executable, "-test.v", "-test.run=^TestNativeWindowsWorkerBoundary$", "-test.timeout=25s", "--", "supervised", dir,
	}))
	if err != nil {
		return 0, err
	}
	start := windows.StartupInfo{Flags: windows.STARTF_USESTDHANDLES, StdInput: windows.Handle(emptyInput.Fd()),
		StdOutput: windows.Handle(output.Fd()), StdErr: windows.Handle(output.Fd())}
	start.Cb = uint32(unsafe.Sizeof(start))
	var proc windows.ProcessInformation
	if err := windows.CreateProcess(program, args, nil, nil, true, windows.CREATE_SUSPENDED, nil, nil, &start, &proc); err != nil {
		return 0, err
	}
	dirMayBeRemoved = false
	assigned := false
	defer func() {
		var cleanup error
		if assigned {
			cleanup = errors.Join(windows.TerminateJobObject(job, 1), emptyJob(job))
		} else {
			cleanup = windows.TerminateProcess(proc.Process, 1)
		}
		cleanup = errors.Join(cleanup, waitProcess(proc.Process, 5000))
		dirMayBeRemoved = cleanup == nil
		result = errors.Join(result, cleanup, windows.CloseHandle(proc.Thread), windows.CloseHandle(proc.Process))
	}()
	if err := windows.AssignProcessToJobObject(job, proc.Process); err != nil {
		return 0, err
	}
	assigned = true
	if _, err := windows.ResumeThread(proc.Thread); err != nil {
		return 0, err
	}
	if err := waitProcess(proc.Process, 30_000); err != nil {
		return 0, err
	}
	err = windows.GetExitCodeProcess(proc.Process, &exit)
	return exit, err
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: supervisor WORKER_TEST TRANSCRIPT")
		os.Exit(2)
	}
	code, err := supervise(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "fixture execution or job cleanup failed:", err)
		os.Exit(2)
	}
	fmt.Printf("{\"testExit\":%d,\"ownedJobCleanupVerified\":true}\n", code)
}
