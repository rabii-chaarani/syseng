package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var kernel32 = windows.NewLazySystemDLL("kernel32.dll")

func main() {
	if len(os.Args) != 2 {
		fmt.Printf("R3_INCONCLUSIVE: expected one fixture image argument, received %d\n", len(os.Args)-1)
		os.Exit(2)
	}
	if !filepath.IsAbs(os.Args[1]) || filepath.Base(os.Args[1]) != "worker-r3.test.exe" {
		fmt.Println("R3_INCONCLUSIVE: expected the absolute worker-r3.test.exe path")
		os.Exit(2)
	}
	code, err := supervise(os.Args[1])
	if err != nil {
		fmt.Println("R3_INCONCLUSIVE: harness supervisor:", err)
		os.Exit(2)
	}
	fmt.Printf("R3_HARNESS_TEARDOWN_VERIFIED controller_exit=%d\n", code)
	os.Exit(int(code))
}

func supervise(exe string) (code uint32, err error) {
	image, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return 0, err
	}
	// Hold the disposable test image read-only through both process creations.
	pin, err := windows.CreateFile(image, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, windows.CloseHandle(pin)) }()
	inherited, err := inJob(windows.CurrentProcess(), 0)
	if err != nil {
		return 0, err
	}
	job, name, err := newHarnessJob()
	if err != nil {
		return 0, err
	}
	var anchor, controller windows.ProcessInformation
	defer func() { err = errors.Join(err, finishHarness(job, anchor, controller, err != nil)) }()
	anchor, err = spawnSuspended(image, []string{exe}, false)
	if err != nil {
		return 0, fmt.Errorf("create suspended anchor: %w", err)
	}
	if err := adopt(job, anchor.Process, inherited); err != nil {
		return 0, fmt.Errorf("anchor: %w", err)
	}
	var creation, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(anchor.Process, &creation, &exited, &kernel, &user); err != nil {
		return 0, err
	}
	args := []string{exe, "-test.v=test2json", "-test.run=^TestNativeWindowsWorkerR3$", "-test.timeout=90s",
		"--", "r3-harness", name, strconv.FormatUint(uint64(anchor.ProcessId), 10), strconv.Itoa(os.Getpid()),
		strconv.FormatInt(creation.Nanoseconds(), 10)}
	controller, err = spawnSuspended(image, args, true)
	if err != nil {
		return 0, fmt.Errorf("create suspended controller: %w", err)
	}
	if err := adopt(job, controller.Process, inherited); err != nil {
		return 0, fmt.Errorf("controller: %w", err)
	}
	fmt.Printf("R3_HARNESS_READY supervisor=%d controller=%d anchor=%d inherited_job=%t\n",
		os.Getpid(), controller.ProcessId, anchor.ProcessId, inherited)
	if previous, err := windows.ResumeThread(controller.Thread); err != nil || previous != 1 {
		return 0, fmt.Errorf("controller first resume suspend count=%d: %v", previous, err)
	}
	if status, err := windows.WaitForSingleObject(controller.Process, 105000); err != nil || status != windows.WAIT_OBJECT_0 {
		return 0, fmt.Errorf("wait for controller status=%#x: %v", status, err)
	}
	if status, err := windows.WaitForSingleObject(anchor.Process, 0); err != nil || status != uint32(windows.WAIT_TIMEOUT) {
		return 0, fmt.Errorf("anchor did not stay live until controller exit, status=%#x: %v", status, err)
	}
	err = windows.GetExitCodeProcess(controller.Process, &code)
	return code, err
}

func newHarnessJob() (windows.Handle, string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return 0, "", err
	}
	name := `Local\Syseng-R3-` + hex.EncodeToString(random[:])
	wide, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, "", err
	}
	h, _, callErr := kernel32.NewProc("CreateJobObjectW").Call(0, uintptr(unsafe.Pointer(wide)))
	if h == 0 {
		return 0, "", fmt.Errorf("create harness Job: %w", callErr)
	}
	job := windows.Handle(h)
	err = configureHarnessJob(job, callErr)
	if err != nil {
		return 0, "", errors.Join(err, windows.CloseHandle(job))
	}
	return job, name, nil
}

func configureHarnessJob(job windows.Handle, creationError error) error {
	if errors.Is(creationError, windows.ERROR_ALREADY_EXISTS) {
		return errors.New("fresh harness Job name already exists")
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if result, _, err := kernel32.NewProc("SetInformationJobObject").Call(uintptr(job),
		windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), unsafe.Sizeof(limits)); result == 0 {
		return fmt.Errorf("set sole harness Job limit: %w", err)
	}
	var observed windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	if result, _, err := kernel32.NewProc("QueryInformationJobObject").Call(uintptr(job),
		windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&observed)), unsafe.Sizeof(observed), 0); result == 0 {
		return fmt.Errorf("query configured harness Job limits: %w", err)
	}
	if observed.BasicLimitInformation.LimitFlags != windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE {
		return errors.New("unexpected harness Job limits")
	}
	return nil
}

func adopt(job, process windows.Handle, wantInherited bool) error {
	inherited, err := inJob(process, 0)
	if err != nil || inherited != wantInherited {
		return fmt.Errorf("ordinary runner Job inheritance=%t, expected %t: %v", inherited, wantInherited, err)
	}
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		return fmt.Errorf("assign additional test-owned Job: %w", err)
	}
	member, err := inJob(process, job)
	if err != nil || !member {
		return fmt.Errorf("exact harness Job membership=%t: %v", member, err)
	}
	return nil
}

func inJob(process, job windows.Handle) (bool, error) {
	var member int32
	if result, _, err := kernel32.NewProc("IsProcessInJob").Call(uintptr(process), uintptr(job), uintptr(unsafe.Pointer(&member))); result == 0 {
		return false, fmt.Errorf("IsProcessInJob: %w", err)
	}
	if member != 0 && member != 1 {
		return false, fmt.Errorf("invalid Job membership BOOL %d", member)
	}
	return member == 1, nil
}

func spawnSuspended(image *uint16, args []string, stdio bool) (pi windows.ProcessInformation, err error) {
	command, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(args))
	if err != nil {
		return pi, err
	}
	var startup windows.StartupInfoEx
	startup.Cb = uint32(unsafe.Sizeof(startup.StartupInfo))
	flags := uint32(windows.CREATE_SUSPENDED)
	if stdio {
		handles := make([]windows.Handle, 3)
		for i, file := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
			self := windows.CurrentProcess()
			if err := windows.DuplicateHandle(self, windows.Handle(file.Fd()), self, &handles[i], 0, true, windows.DUPLICATE_SAME_ACCESS); err != nil {
				return pi, err
			}
			defer func(handle windows.Handle) { err = errors.Join(err, windows.CloseHandle(handle)) }(handles[i])
		}
		attributes, err := windows.NewProcThreadAttributeList(1)
		if err != nil {
			return pi, err
		}
		defer attributes.Delete()
		if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(&handles[0]), uintptr(len(handles))*unsafe.Sizeof(handles[0])); err != nil {
			return pi, err
		}
		startup.Cb = uint32(unsafe.Sizeof(startup))
		startup.Flags = windows.STARTF_USESTDHANDLES
		startup.StdInput, startup.StdOutput, startup.StdErr = handles[0], handles[1], handles[2]
		startup.ProcThreadAttributeList = attributes.List()
		flags |= windows.EXTENDED_STARTUPINFO_PRESENT
	}
	err = windows.CreateProcess(image, command, nil, nil, stdio, flags, nil, nil, &startup.StartupInfo, &pi)
	return pi, err
}

func finishHarness(job windows.Handle, anchor, controller windows.ProcessInformation, failed bool) error {
	var err error
	if failed {
		err = windows.TerminateJobObject(job, 2)
	}
	err = errors.Join(err, reap(controller), reap(anchor))
	if drain := drainHarnessJob(job); drain != nil {
		err = errors.Join(err, drain, windows.TerminateJobObject(job, 2), drainHarnessJob(job))
	}
	return errors.Join(err, windows.CloseHandle(job))
}

func reap(pi windows.ProcessInformation) error {
	if pi.Process == 0 {
		return nil
	}
	status, err := windows.WaitForSingleObject(pi.Process, 0)
	if err == nil && status == uint32(windows.WAIT_TIMEOUT) {
		killErr := windows.TerminateProcess(pi.Process, 2)
		status, err = windows.WaitForSingleObject(pi.Process, 5000)
		if status != windows.WAIT_OBJECT_0 {
			err = errors.Join(killErr, err, fmt.Errorf("original process %d did not signal", pi.ProcessId))
		}
	}
	if status != windows.WAIT_OBJECT_0 && err == nil {
		err = fmt.Errorf("unexpected process %d wait status %#x", pi.ProcessId, status)
	}
	return errors.Join(err, windows.CloseHandle(pi.Thread), windows.CloseHandle(pi.Process))
}

func drainHarnessJob(job windows.Handle) error {
	var accounting struct {
		userTime, kernelTime, periodUserTime, periodKernelTime int64
		faults, processes, active, terminated                  uint32
	}
	query := kernel32.NewProc("QueryInformationJobObject")
	until := time.Now().Add(2 * time.Second)
	for time.Now().Before(until) {
		if result, _, err := query.Call(uintptr(job), windows.JobObjectBasicAccountingInformation,
			uintptr(unsafe.Pointer(&accounting)), unsafe.Sizeof(accounting), 0); result == 0 {
			return fmt.Errorf("query harness Job drain: %w", err)
		}
		if accounting.active == 0 {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("harness Job still holds %d active processes", accounting.active)
}
