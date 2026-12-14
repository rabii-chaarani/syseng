//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestMCPDispatchSenderRejectsInvalidFramesAndWrongReplyVariants(t *testing.T) {
	call := contracts.GenerateSource{Model: contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "snapshot-a"}, TargetLanguage: "Go"}
	for _, c := range []struct {
		name, response, contains string
	}{
		{"admission refusal", "{\"error\":\"broker declined this peer\"}\n", "broker declined this peer"},
		{"both payload and error", "{\"payload\":{\"returnedFiles\":[\"fixture.go\"]},\"error\":\"denied\"}\n", ""},
		{"neither payload nor error", "{}\n", ""},
		{"null payload", "{\"payload\":null}\n", ""},
		{"explicit blank error", "{\"error\":\" \"}\n", ""},
		{"duplicated payload", "{\"payload\":{},\"payload\":{\"returnedFiles\":[\"fixture.go\"]}}\n", ""},
		{"case-alias member", "{\"Payload\":{\"returnedFiles\":[\"fixture.go\"]}}\n", ""},
		{"JSON is complete but frame is not terminated", "{\"payload\":{\"returnedFiles\":[\"fixture.go\"]}}", ""},
		{"truncated JSON", "{\"payload\":{\"returnedFiles\":[", ""},
		{"malformed JSON", "{\"payload\":}\n", ""},
		{"additional JSON in the same frame", "{\"payload\":{\"returnedFiles\":[\"fixture.go\"]}} {}\n", ""},
		{"EOF", "", ""},
		{"wrong typed variant", "{\"payload\":{\"blocker\":\"different operation\"}}\n", "not a typed source reply"},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := startDispatchResponseFault(t, c.response)
			sender := dispatchClientFor(t, path, nil)
			reply, err := sender.Send(t.Context(), "fault-id", call)
			if reply != nil || err == nil || c.contains != "" && !strings.Contains(err.Error(), c.contains) {
				t.Fatalf("invalid frame returned reply = %#v, error = %v", reply, err)
			}
		})
	}
}

func TestMCPDispatchSenderPropagatesCancelToTrustedDialer(t *testing.T) {
	dialing := make(chan struct{})
	connect := func(ctx context.Context) (net.Conn, error) {
		close(dialing)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	sender, err := codexadapter.NewAgentDispatchSender(connect, encodeDispatchClientFixture, decodeDispatchClientFixture)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := sender.Send(ctx, int64(0), contracts.GenerateSource{})
		done <- err
	}()
	select {
	case <-dialing:
	case <-time.After(3 * time.Second):
		t.Fatal("dispatch did not call the trusted connector")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled dial returned %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("dispatch dial did not stop")
	}
}

func startDispatchResponseFault(t *testing.T, response string) string {
	t.Helper()
	dir, err := os.MkdirTemp("/private/tmp", "sxdf-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	done := make(chan error, 1)
	go func() {
		conn, err := listener.AcceptUnix()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		var envelope json.RawMessage
		if err := json.NewDecoder(conn).Decode(&envelope); err != nil {
			done <- err
			return
		}
		_, err = conn.Write([]byte(response))
		done <- err
	}()
	t.Cleanup(func() {
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("fault peer did not send its response: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("fault peer did not finish")
		}
	})
	return path
}
