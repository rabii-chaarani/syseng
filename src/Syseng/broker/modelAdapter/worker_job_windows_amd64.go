package modeladapter

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const workerDrainMillis = 5000

var workerKernel32 = windows.NewLazySystemDLL("kernel32.dll")

type windowsWorkerJob struct {
	handle   windows.Handle
	child    windows.ProcessInformation
	assigned bool
	drained  bool
}

func newWindowsWorkerJob() (*windowsWorkerJob, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("create worker Job Object: %w", err)
	}
	var limit windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limit.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	result, _, err := workerKernel32.NewProc("SetInformationJobObject").Call(uintptr(job),
		windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limit)), unsafe.Sizeof(limit))
	if result == 0 {
		return nil, errors.Join(fmt.Errorf("set worker Job Object limits: %w", err), windows.CloseHandle(job))
	}
	return &windowsWorkerJob{handle: job}, nil
}

func (j *windowsWorkerJob) assign() error {
	if err := windows.AssignProcessToJobObject(j.handle, j.child.Process); err != nil {
		return fmt.Errorf("assign suspended worker to Job Object: %w", err)
	}
	j.assigned = true
	var member int32
	result, _, err := workerKernel32.NewProc("IsProcessInJob").Call(uintptr(j.child.Process), uintptr(j.handle), uintptr(unsafe.Pointer(&member)))
	if result == 0 {
		return fmt.Errorf("verify worker Job Object assignment: %w", err)
	}
	if member != 1 {
		return errors.New("suspended worker is outside its Job Object")
	}
	return nil
}

func (j *windowsWorkerJob) wait(ctx context.Context) error {
	for {
		status, err := windows.WaitForSingleObject(j.child.Process, 20)
		if err != nil || (status != windows.WAIT_OBJECT_0 && status != uint32(windows.WAIT_TIMEOUT)) {
			return fmt.Errorf("wait for worker status %#x: %v", status, err)
		}
		if status == windows.WAIT_OBJECT_0 {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
}

func (j *windowsWorkerJob) drain() error {
	if err := windows.TerminateJobObject(j.handle, 1); err != nil {
		return fmt.Errorf("terminate worker Job Object: %w", err)
	}
	if err := requireWorkerExit(j.child.Process); err != nil {
		return err
	}
	deadline := time.Now().Add(workerDrainMillis * time.Millisecond)
	for time.Now().Before(deadline) {
		active, err := workerJobActive(j.handle)
		if err != nil {
			return err
		}
		if active == 0 {
			j.drained = true
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return errors.New("worker Job Object did not drain")
}

func workerJobActive(job windows.Handle) (uint32, error) {
	var accounting struct {
		userTime, kernelTime, periodUserTime, periodKernelTime int64
		faults, processes, active, terminated                  uint32
	}
	result, _, err := workerKernel32.NewProc("QueryInformationJobObject").Call(uintptr(job), windows.JobObjectBasicAccountingInformation,
		uintptr(unsafe.Pointer(&accounting)), unsafe.Sizeof(accounting), 0)
	if result == 0 {
		return 0, fmt.Errorf("query worker Job Object accounting: %w", err)
	}
	return accounting.active, nil
}

func requireWorkerExit(process windows.Handle) error {
	status, err := windows.WaitForSingleObject(process, workerDrainMillis)
	if err != nil || status != windows.WAIT_OBJECT_0 {
		return fmt.Errorf("wait for original worker to exit, status %#x: %v", status, err)
	}
	return nil
}

func (j *windowsWorkerJob) close() error {
	var err error
	if j.child.Process != 0 {
		if j.assigned {
			if !j.drained {
				err = j.drain()
			}
		} else {
			// A failed assignment can leave a suspended worker outside the job.
			err = stopSuspendedWorker(j.child.Process)
		}
		err = errors.Join(err, windows.CloseHandle(j.child.Thread), windows.CloseHandle(j.child.Process))
	}
	return errors.Join(err, windows.CloseHandle(j.handle))
}

func stopSuspendedWorker(process windows.Handle) error {
	stop := windows.TerminateProcess(process, 1)
	if wait := requireWorkerExit(process); wait != nil {
		return errors.Join(stop, wait)
	}
	return nil
}
