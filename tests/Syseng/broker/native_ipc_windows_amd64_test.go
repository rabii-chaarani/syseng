package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

func pipeProfile(t *testing.T) broker.WindowsPipeConfig {
	return broker.WindowsPipeConfig{
		Enabled: true, Name: fmt.Sprintf("syseng-%d-%d", os.Getpid(), time.Now().UnixNano()),
		Client: windows.CurrentProcess(), Channel: "agent.dispatch",
		Caller: contracts.AuthenticatedCaller{ProjectId: "local-project", PrincipalId: "enrolled", Role: contracts.CallerRoleAgent},
	}
}

func servePipe(t *testing.T, config broker.WindowsPipeConfig, handler broker.WindowsPipeHandler) (context.CancelFunc, <-chan error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	ready := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- broker.ServeWindowsPipe(ctx, config, handler, ready) }()
	select {
	case err := <-done:
		t.Fatalf("listen: %v", err)
	case <-ctx.Done():
		t.Fatal("pipe never ready")
	case <-ready:
	}
	return cancel, done
}

func awaitPipe(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(12 * time.Second):
		t.Fatal("pipe server did not retire")
		return nil
	}
}

func TestWindowsPipeLocalDispatch(t *testing.T) {
	for _, channel := range []string{"agent.dispatch", "host.observation", "engineer.workflow", "engineer.review"} {
		t.Run(channel, func(t *testing.T) {
			cfg := pipeProfile(t)
			cfg.Channel = channel
			if strings.HasPrefix(channel, "engineer.") {
				cfg.Caller.Role = contracts.CallerRoleEngineer
			}
			var calls atomic.Int32
			payload := json.RawMessage(`{"role":"forged","data":[]}`)
			_, done := servePipe(t, cfg, func(ctx context.Context, c contracts.AuthenticatedCaller, data json.RawMessage) (json.RawMessage, error) {
				calls.Add(1)
				if c != cfg.Caller || string(data) != string(payload) {
					return nil, errors.New("untrusted identity or payload")
				}
				return json.RawMessage(`{"ok":true}`), nil
			})
			reply, err := broker.CallWindowsPipe(t.Context(), cfg.Name, windows.CurrentProcess(), channel, payload)
			if err != nil || string(reply) != `{"ok":true}` {
				t.Fatalf("reply=%s err=%v", reply, err)
			}
			if err := awaitPipe(t, done); err != nil || calls.Load() != 1 {
				t.Fatalf("dispatch count %d, %v", calls.Load(), err)
			}
		})
	}
}

func noPipeEffect(t *testing.T) broker.WindowsPipeHandler {
	return func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
		t.Error("denied request reached a handler")
		return nil, errors.New("unexpected dispatch")
	}
}

func TestWindowsPipeWrongRole(t *testing.T) {
	cfg := pipeProfile(t)
	_, done := servePipe(t, cfg, noPipeEffect(t))
	_, err := broker.CallWindowsPipe(t.Context(), cfg.Name, windows.CurrentProcess(), "engineer.review", json.RawMessage(`{"role":"engineer"}`))
	if err == nil || awaitPipe(t, done) == nil {
		t.Fatal("agent dispatched an engineer request")
	}
	cfg.Channel = "engineer.review"
	if err := broker.ServeWindowsPipe(t.Context(), cfg, noPipeEffect(t), nil); err == nil {
		t.Fatal("contradictory role enrollment accepted")
	}
}

func TestWindowsPipeRemoteRefusal(t *testing.T) {
	cfg := pipeProfile(t)
	for _, name := range []string{`\\remote\pipe\syseng`, `\\.\pipe\syseng`, `nested\name`, `nested/name`, ".", "..", ""} {
		cfg.Name = name
		if err := broker.ServeWindowsPipe(t.Context(), cfg, noPipeEffect(t), nil); err == nil {
			t.Fatalf("accepted nonlocal endpoint %q", name)
		}
		if _, err := broker.CallWindowsPipe(t.Context(), name, windows.CurrentProcess(), cfg.Channel, json.RawMessage("{}")); err == nil {
			t.Fatalf("dialed nonlocal endpoint %q", name)
		}
	}
}

func TestWindowsPipeDisabled(t *testing.T) {
	cfg := pipeProfile(t)
	cfg.Enabled = false
	if err := broker.ServeWindowsPipe(t.Context(), cfg, noPipeEffect(t), nil); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("disabled result: %v", err)
	}
}

func TestWindowsPipeCancellation(t *testing.T) {
	cfg := pipeProfile(t)
	cancel, done := servePipe(t, cfg, noPipeEffect(t))
	if err := broker.ServeWindowsPipe(t.Context(), cfg, noPipeEffect(t), nil); err == nil {
		t.Fatal("second server took the endpoint")
	}
	cancel()
	if err := awaitPipe(t, done); !errors.Is(err, context.Canceled) {
		t.Fatalf("accept cancellation: %v", err)
	}
}

func TestWindowsPipeExecutableIdentity(t *testing.T) {
	// A second process executing the identical image must not receive the enrolled role.
	image, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	other := exec.CommandContext(ctx, image, "-test.run=^TestPipeIdlePeer$")
	other.Env = append(os.Environ(), "SYSENG_IDLE_PIPE_PEER=1")
	stdin, err := other.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		stdin.Close()
		if other.ProcessState == nil {
			_ = other.Wait()
		}
	}()
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, uint32(other.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	cfg := pipeProfile(t)
	cfg.Client = handle
	_, done := servePipe(t, cfg, noPipeEffect(t))
	if _, err := broker.CallWindowsPipe(ctx, cfg.Name, windows.CurrentProcess(), cfg.Channel, json.RawMessage("{}")); err == nil || awaitPipe(t, done) == nil {
		t.Fatal("unenrolled peer admitted")
	}
	cfg = pipeProfile(t)
	_, done = servePipe(t, cfg, noPipeEffect(t))
	if _, err := broker.CallWindowsPipe(ctx, cfg.Name, handle, cfg.Channel, json.RawMessage("{}")); err == nil || awaitPipe(t, done) == nil {
		t.Fatal("client trusted the wrong broker")
	}
	stdin.Close()
	if err := other.Wait(); err != nil {
		t.Fatal(err)
	}
	cfg = pipeProfile(t)
	cfg.Client = handle
	if err := broker.ServeWindowsPipe(ctx, cfg, noPipeEffect(t), nil); err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("dead enrollment accepted: %v", err)
	}
}

func TestPipeIdlePeer(t *testing.T) {
	if os.Getenv("SYSENG_IDLE_PIPE_PEER") == "1" {
		_, _ = os.Stdin.Read(make([]byte, 1))
	}
}
