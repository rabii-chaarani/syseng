//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type sdkDispatchProbe struct {
	decoded atomic.Int32
	calls   chan contracts.AgentDispatch
	late    chan struct{}
}

func TestSDKDispatchWiringPreservesCanonicalProtectedCalls(t *testing.T) {
	probe := &sdkDispatchProbe{calls: make(chan contracts.AgentDispatch, 12), late: make(chan struct{})}
	endpoint := startSDKWiringBroker(t, probe)
	wire := startSDKDispatchWire(t, endpoint, "enabled", true)
	for _, id := range []string{"9223372036854775807", `"9223372036854775807"`} {
		wire.call(t, id, nativeSourceCall)
		checkWiredAttempt(t, readTypedNativeDispatch(t, probe.calls), id, "snapshot-a")
		assertWiredSourceResult(t, wire.readToID(t, id), "wired.go")
	}

	wire.call(t, "2", strings.Replace(nativeSourceCall, "snapshot-a", "blocked", 1))
	checkWiredAttempt(t, readTypedNativeDispatch(t, probe.calls), "2", "blocked")
	assertWiredSourceResult(t, wire.readToID(t, "2"), "")

	wire.call(t, "3", strings.Replace(nativeSourceCall, "snapshot-a", "hold", 1))
	checkWiredAttempt(t, readTypedNativeDispatch(t, probe.calls), "3", "hold")
	wire.write(t, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":3,"reason":"canceled after protected receiver saw the call"}}`)
	select {
	case <-probe.late:
	case <-time.After(3 * time.Second):
		t.Fatal("native MCP cancellation did not reach the protected receiving peer")
	}
	wire.call(t, "4", nativeSourceCall)
	checkWiredAttempt(t, readTypedNativeDispatch(t, probe.calls), "4", "snapshot-a")
	assertWiredSourceResult(t, wire.readToID(t, "4"), "wired.go")
}

func TestSDKDispatchWiringBlocksUnboundOrInvalidCalls(t *testing.T) {
	probe := &sdkDispatchProbe{calls: make(chan contracts.AgentDispatch, 4), late: make(chan struct{})}
	endpoint := startSDKWiringBroker(t, probe)
	unbound := startSDKDispatchWire(t, endpoint, "enabled", false)
	unbound.call(t, "2", nativeSourceCall)
	assertWiredToolError(t, unbound.readToID(t, "2"))

	bound := startSDKDispatchWire(t, endpoint, "enabled", true)
	bound.call(t, "2", `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"snapshot-a"},"targetLanguage":"Go","caller":"forged"}`)
	assertWiredToolError(t, bound.readToID(t, "2"))

	disabled := startSDKDispatchWire(t, endpoint, "disabled", true)
	disabled.write(t, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	available := disabled.readToID(t, "2")
	var listed struct{ Tools []json.RawMessage }
	if len(available.Error) != 0 || json.Unmarshal(available.Result, &listed) != nil || len(listed.Tools) != 0 {
		t.Fatalf("disabled SDK path advertised a tool: %s / %s", available.Result, available.Error)
	}
	disabled.call(t, "3", nativeSourceCall)
	if result := disabled.readToID(t, "3"); len(result.Error) == 0 {
		t.Fatalf("disabled SDK path accepted a call: %s", result.Result)
	}
	if probe.decoded.Load() != 0 || len(probe.calls) != 0 {
		t.Fatal("unbound, disabled or malformed request reached protected decoding")
	}
}

func startSDKWiringBroker(t *testing.T, probe *sdkDispatchProbe) *codexObservationSocket {
	t.Helper()
	dir, err := os.MkdirTemp("/private/tmp", "sxsdk-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	endpoint := &codexObservationSocket{path: filepath.Join(dir, "s"), ctx: ctx}
	done := make(chan error, 1)
	decoder := func(tool string, raw json.RawMessage) (contracts.AgentCall, error) {
		probe.decoded.Add(1)
		if tool != "syseng_generate_source" {
			return nil, errors.New("unexpected controlled tool")
		}
		var call contracts.GenerateSource
		err := json.Unmarshal(raw, &call)
		return call, err
	}
	go func() {
		session := broker.UnixAgentDispatchSession{Caller: fixtureObservedCaller(), SessionID: "sdk-registered-session", Route: "sdk-mcp", ProfileID: "native-sdk"}
		done <- broker.ServeUnixAgentDispatch(ctx, endpoint.path, endpoint.resolveKernelPeer, session, decoder, nativeDispatchBinder, probe.broker)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("SDK wiring broker exit: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("SDK wiring broker did not stop")
		}
	})
	waitForSocket(t, ctx, endpoint.path)
	checkSocketProtection(t, dir, endpoint.path)
	return endpoint
}

func (probe *sdkDispatchProbe) broker(ctx context.Context, port contracts.AgentDispatchPort) error {
	call := <-port.Dispatch
	probe.calls <- call
	request := call.Request.(contracts.GenerateSource)
	switch request.Model.SnapshotKey {
	case "blocked":
		port.Reply <- contracts.SourceGenerationReply{Incomplete: true, Blockers: modelvalue.List[string]{"controlled model blocker"}}
	case "hold":
		<-ctx.Done()
		port.Reply <- wiredSourceReply("late-wired.go")
		close(probe.late)
	default:
		port.Reply <- wiredSourceReply("wired.go")
	}
	return nil
}

func wiredSourceReply(path string) contracts.SourceGenerationReply {
	language := "Go"
	return contracts.SourceGenerationReply{
		ReplyLanguage: &language, Files: modelvalue.List[brokercontracts.SourceFile]{{Path: path, Contents: "package wired\n"}},
		ReturnedFiles: modelvalue.List[string]{path},
	}
}

func checkWiredAttempt(t *testing.T, got contracts.AgentDispatch, id, snapshot string) {
	t.Helper()
	want := contracts.GenerateSource{Model: contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: snapshot}, TargetLanguage: "Go"}
	fingerprint := "fp:" + snapshot
	idJSON, err := json.Marshal([2]string{"sdk-registered-session", id})
	if err != nil {
		t.Fatal(err)
	}
	expect := contracts.AgentAttempt{Caller: fixtureObservedCaller(), ProfileId: "native-sdk", ActualRoute: "sdk-mcp",
		Operation: "syseng_generate_source", AttemptId: string(idJSON), RequestFingerprint: &fingerprint}
	if got.Request != want || !reflect.DeepEqual(got.Attempt, expect) {
		t.Fatalf("wire ID or authenticated request was changed: got %#v, want %#v with %#v", got, expect, want)
	}
}

type wiredMCPResult struct {
	IsError    bool                          `json:"isError"`
	Structured json.RawMessage               `json:"structuredContent"`
	Content    []struct{ Type, Text string } `json:"content"`
}

func assertWiredSourceResult(t *testing.T, message fixedSDKMessage, wantedPath string) {
	t.Helper()
	var result wiredMCPResult
	if len(message.Error) != 0 || json.Unmarshal(message.Result, &result) != nil || result.IsError ||
		len(result.Structured) == 0 || len(result.Content) != 1 || result.Content[0].Type != "text" {
		t.Fatalf("expected a modeled SDK reply, got %s and %s", message.Result, message.Error)
	}
	var structured, text contracts.SourceGenerationReply
	if json.Unmarshal(result.Structured, &structured) != nil || json.Unmarshal([]byte(result.Content[0].Text), &text) != nil || !reflect.DeepEqual(text, structured) {
		t.Fatalf("typed structured and text replies differ: %s / %s", result.Structured, result.Content[0].Text)
	}
	if wantedPath == "" {
		if len(structured.Files) != 0 || !reflect.DeepEqual(structured.Blockers, modelvalue.List[string]{"controlled model blocker"}) {
			t.Fatalf("typed blocker changed: %#v", structured)
		}
		return
	}
	want := modelvalue.List[brokercontracts.SourceFile]{{Path: wantedPath, Contents: "package wired\n"}}
	if !reflect.DeepEqual(structured.Files, want) {
		t.Fatalf("received files %#v, want exact %#v", structured.Files, want)
	}
}

func assertWiredToolError(t *testing.T, message fixedSDKMessage) {
	t.Helper()
	var result wiredMCPResult
	if len(message.Error) == 0 && (json.Unmarshal(message.Result, &result) != nil || !result.IsError || len(result.Structured) != 0 ||
		strings.Contains(string(message.Result), "wired.go")) {
		t.Fatalf("denied call emitted a source reply: %s", message.Result)
	}
}
