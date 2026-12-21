package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

// A private inherited stream provides the endpoint and live parent identity.
// The client cannot choose its role or enroll itself by sending JSON.
func TestWindowsPipeEnrolledProcess(t *testing.T) {
	if os.Getenv("SYSENG_TEST_PIPE_CLIENT") == "1" {
		callParentPipe(t)
		return
	}
	image, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, image, "-test.run=^TestWindowsPipeEnrolledProcess$")
	child.Env = append(os.Environ(), "SYSENG_TEST_PIPE_CLIENT=1")
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	input, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			cancel()
			_ = child.Wait()
		}
	}()
	cfg := pipeProfile(t)
	cfg.Client, err = windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, uint32(child.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(cfg.Client)
	_, done := servePipe(t, cfg, func(_ context.Context, caller contracts.AuthenticatedCaller, _ json.RawMessage) (json.RawMessage, error) {
		if caller != cfg.Caller {
			return nil, errors.New("wrong enrolled identity")
		}
		return json.RawMessage(`{"accepted":true}`), nil
	})
	if _, err := fmt.Fprintln(input, cfg.Name, os.Getpid()); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err != nil {
		t.Fatalf("enrolled client: %v", err)
	}
	if err := awaitPipe(t, done); err != nil {
		t.Fatal(err)
	}
}

func callParentPipe(t *testing.T) {
	var name string
	var pid uint32
	if _, err := fmt.Fscanln(os.Stdin, &name, &pid); err != nil {
		t.Fatal(err)
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	reply, err := broker.CallWindowsPipe(t.Context(), name, handle, "agent.dispatch", json.RawMessage(`{"principalId":"forged"}`))
	if err != nil || string(reply) != `{"accepted":true}` {
		t.Fatalf("child reply=%q error=%v", reply, err)
	}
}

// This loopback check never contacts an external host. A runner that has
// no SMB transport cannot supply evidence about remote-client policy.
func TestWindowsPipeLoopback(t *testing.T) {
	cfg := pipeProfile(t)
	_, done := servePipe(t, cfg, func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
		return json.RawMessage(`{"local":true}`), nil
	})
	remote, err := windows.UTF16PtrFromString(`\\127.0.0.1\pipe\` + cfg.Name)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(remote, windows.FILE_READ_DATA|windows.FILE_WRITE_DATA, 0, nil, windows.OPEN_EXISTING, windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if err == nil {
		windows.CloseHandle(h)
		t.Fatal("endpoint admitted SMB loopback")
	}
	switch err {
	case windows.ERROR_ACCESS_DENIED, windows.ERROR_NETWORK_ACCESS_DENIED:
		t.Logf("SMB loopback access denied: %v", err)
	case windows.ERROR_BAD_NETPATH, windows.ERROR_BAD_NET_NAME, windows.ERROR_PATH_NOT_FOUND, windows.ERROR_FILE_NOT_FOUND, windows.ERROR_NETWORK_UNREACHABLE:
		t.Logf("SMB loopback unavailable: %v; independent remote policy qualification remains open", err)
	default:
		t.Fatalf("unexpected SMB result: %v", err)
	}
	reply, err := broker.CallWindowsPipe(t.Context(), cfg.Name, windows.CurrentProcess(), cfg.Channel, json.RawMessage("{}"))
	if err != nil || string(reply) != `{"local":true}` {
		t.Fatalf("local control: %s %v", reply, err)
	}
	if err := awaitPipe(t, done); err != nil {
		t.Fatal(err)
	}
}
