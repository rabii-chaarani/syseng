package broker_test

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var createIPCClientProcess = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateProcessWithLogonW")

func startWindowsIPCClient(t *testing.T, account string, args ...string) windows.ProcessInformation {
	t.Helper()
	dir := os.Getenv("SYSENG_IPC_FIXTURE_DIR")
	password := os.Getenv("SYSENG_IPC_FIXTURE_PASSWORD")
	if dir == "" || password == "" || account == "" {
		t.Fatal("native IPC test requires disposable accounts and an accessible fixture directory")
	}
	app := filepath.Join(dir, "ipc.test.exe")
	cmd := windows.ComposeCommandLine(append([]string{app, "-test.run=^TestWindowsIPCClientProcess$", "--"}, args...))
	var startup windows.StartupInfo
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	// Keep strings in local pointer variables for the duration of the native call.
	user := windows.StringToUTF16Ptr(account)
	domain := windows.StringToUTF16Ptr(".")
	secret := windows.StringToUTF16Ptr(password)
	application := windows.StringToUTF16Ptr(app)
	command := windows.StringToUTF16Ptr(cmd)
	directory := windows.StringToUTF16Ptr(dir)
	result, _, callErr := createIPCClientProcess.Call(
		uintptr(unsafe.Pointer(user)), uintptr(unsafe.Pointer(domain)), uintptr(unsafe.Pointer(secret)), 0,
		uintptr(unsafe.Pointer(application)), uintptr(unsafe.Pointer(command)),
		windows.CREATE_SUSPENDED|windows.CREATE_NO_WINDOW, 0, uintptr(unsafe.Pointer(directory)),
		uintptr(unsafe.Pointer(&startup)), uintptr(unsafe.Pointer(&process)),
	)
	if result == 0 {
		t.Fatalf("start disposable client %q: %v", account, callErr)
	}
	t.Cleanup(func() {
		_ = windows.TerminateProcess(process.Process, 255)
		_, _ = windows.WaitForSingleObject(process.Process, 2000)
		_ = windows.CloseHandle(process.Thread)
		_ = windows.CloseHandle(process.Process)
	})
	return process
}

func finishWindowsIPCClient(t *testing.T, process windows.ProcessInformation) {
	t.Helper()
	if _, err := windows.ResumeThread(process.Thread); err != nil {
		t.Fatalf("resume client: %v", err)
	}
	result, err := windows.WaitForSingleObject(process.Process, 5000)
	if err != nil || result != windows.WAIT_OBJECT_0 {
		t.Fatalf("wait for client %d: result=%d err=%v", process.ProcessId, result, err)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process.Process, &code); err != nil || code != 0 {
		t.Fatalf("client %d exit=%d err=%v", process.ProcessId, code, err)
	}
}

func TestWindowsIPCClientProcess(t *testing.T) {
	args := flag.Args()
	if len(args) == 0 {
		return
	}
	if len(args) != 5 {
		os.Exit(10)
	}
	pipe, channel, claim, want, rights := args[0], args[1], args[2], args[3], args[4]
	err := runWindowsIPCClient(pipe, channel, claim, want, rights)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errno, ok := err.(syscall.Errno); ok && errno > 0 && errno < 20000 {
			os.Exit(20000 + int(errno))
		}
		os.Exit(11)
	}
}

func runWindowsIPCClient(pipe, channel, claim, want, rights string) error {
	name, err := windows.UTF16PtrFromString(pipe)
	if err != nil {
		return err
	}
	mask := uint32(windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.SYNCHRONIZE)
	if rights != "" {
		value, err := strconv.ParseUint(rights, 10, 32)
		if err != nil {
			return err
		}
		mask = uint32(value)
	}
	var handle windows.Handle
	deadline := time.Now().Add(3 * time.Second)
	for {
		handle, err = windows.CreateFile(name, mask, 0, nil, windows.OPEN_EXISTING,
			windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
		if err == nil || time.Now().After(deadline) ||
			(!errors.Is(err, windows.ERROR_PIPE_BUSY) && !errors.Is(err, windows.ERROR_FILE_NOT_FOUND)) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if want == "windows:access-denied" {
		if err == nil {
			_ = windows.CloseHandle(handle)
		}
		if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return fmt.Errorf("opening client handle returned %v", err)
		}
		return nil
	}
	if err != nil {
		return err
	}
	conn := os.NewFile(uintptr(handle), pipe)
	defer conn.Close()
	request := struct {
		Channel string          `json:"channel"`
		Payload json.RawMessage `json:"payload"`
	}{Channel: channel, Payload: json.RawMessage(claim)}
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return err
	}
	var reply struct {
		Payload json.RawMessage `json:"payload"`
		Error   string          `json:"error"`
	}
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		return err
	}
	if reply.Error == want && len(reply.Payload) == 0 || string(reply.Payload) == want && reply.Error == "" {
		return nil
	}
	return fmt.Errorf("reply=%s error=%q, want %q", reply.Payload, reply.Error, want)
}
