package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

func pipeTestStream(t *testing.T, name string) *os.File {
	t.Helper()
	path, err := windows.UTF16PtrFromString(`\\.\pipe\` + name)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(path, windows.FILE_READ_DATA|windows.FILE_WRITE_DATA|windows.FILE_READ_ATTRIBUTES|windows.SYNCHRONIZE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if err != nil {
		t.Fatal(err)
	}
	f := os.NewFile(uintptr(h), name)
	t.Cleanup(func() { _ = f.Close() })
	if err := f.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("{\"channel\":\"agent.dispatch\",\"payload\":{}}\n"); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestWindowsPipeReplyLifetime(t *testing.T) {
	for _, mode := range []string{"slow reader", "shutdown without reader"} {
		t.Run(mode, func(t *testing.T) {
			cfg := pipeProfile(t)
			entered := make(chan struct{})
			data := json.RawMessage(`"` + strings.Repeat("x", 256<<10) + `"`)
			cancel, done := servePipe(t, cfg, func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
				close(entered)
				return data, nil
			})
			pipe := pipeTestStream(t, cfg.Name)
			select {
			case <-entered:
			case err := <-done:
				t.Fatalf("premature exit %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("handler not called")
			}
			if mode == "shutdown without reader" {
				cancel()
				if err := awaitPipe(t, done); !errors.Is(err, context.Canceled) {
					t.Fatalf("shutdown: %v", err)
				}
				return
			}
			var reply struct{ Payload json.RawMessage }
			if err := json.NewDecoder(pipe).Decode(&reply); err != nil || string(reply.Payload) != string(data) {
				t.Fatalf("incomplete reply: %v", err)
			}
			if err := pipe.Close(); err != nil {
				t.Fatal(err)
			}
			if err := awaitPipe(t, done); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestWindowsPipeDisconnectCancelsHandler(t *testing.T) {
	cfg := pipeProfile(t)
	entered := make(chan struct{})
	_, done := servePipe(t, cfg, func(ctx context.Context, _ contracts.AuthenticatedCaller, _ json.RawMessage) (json.RawMessage, error) {
		close(entered)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	pipe := pipeTestStream(t, cfg.Name)
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("premature exit %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("handler not called")
	}
	if err := pipe.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("disconnected request passed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("disconnect did not cancel handler")
	}
}

func TestWindowsPipeConnectCancelRace(t *testing.T) {
	for range 8 {
		cfg := pipeProfile(t)
		cancel, done := servePipe(t, cfg, noPipeEffect(t))
		dialed := make(chan struct{})
		go func() {
			defer close(dialed)
			ctx, stop := context.WithTimeout(t.Context(), time.Second)
			defer stop()
			_, _ = broker.CallWindowsPipe(ctx, cfg.Name, windows.CurrentProcess(), "engineer.review", json.RawMessage("{}"))
		}()
		cancel()
		<-dialed
		if err := awaitPipe(t, done); err == nil {
			t.Fatal("denied request passed")
		}
	}
}
