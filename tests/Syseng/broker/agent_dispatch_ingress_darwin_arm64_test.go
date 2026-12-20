//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const nativeSourceCall = `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"snapshot-a"},"targetLanguage":"Go"}`
const nativeScaffoldCall = `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"snapshot-b"}}`

type nativeDispatchProbe struct {
	decodes atomic.Int32
	calls   chan contracts.AgentDispatch
	late    chan struct{}
}

func TestNativeProtectedAgentDispatch(t *testing.T) {
	probe := &nativeDispatchProbe{calls: make(chan contracts.AgentDispatch, 12), late: make(chan struct{})}
	caller := fixtureObservedCaller()
	first := startNativeDispatchProbe(t, "session-a", &caller, probe)
	second := startNativeDispatchProbe(t, "session-b", &caller, probe)
	unbound := startNativeDispatchProbe(t, "session-unbound", nil, probe)
	engineer := caller
	engineer.Role = contracts.CallerRoleEngineer
	otherRole := startNativeDispatchProbe(t, "session-engineer", &engineer, probe)
	observer := caller
	observer.PrincipalId = "same-uid-observer"
	otherBinding := startNativeDispatchProbe(t, "session-observer", &observer, probe)

	for _, socket := range []string{unbound, otherRole, otherBinding} {
		conn := dialNativeDispatch(t, socket)
		reply := readNativeDispatch(t, conn)
		if reply.Error == "" || len(reply.Payload) != 0 {
			t.Fatalf("unbound or non-adapter native peer was allowed before writing: %+v", reply)
		}
	}
	if probe.decodes.Load() != 0 || len(probe.calls) != 0 {
		t.Fatal("unbound native roles reached decoder or dispatch")
	}
	for _, payload := range []string{
		`{"requestId":null,"tool":"syseng_generate_source","request":{}}`,
		`{"requestId":7,"tool":"syseng_generate_source","request":{},"profileId":"caller-asserted"}`,
		`{"requestId":7,"tool":"syseng_generate_source","request":{},"caller":{"principalId":"claimed","projectId":"fixture","role":"agent"}}`,
		`{"requestId":7,"tool":"syseng_generate_source","request":{},"sessionId":"caller-asserted"}`,
		`{"requestId":7,"requestId":"7","tool":"syseng_generate_source","request":{}}`,
		`{"requestId":7,"tool":"not-catalogued","request":{}}`,
	} {
		reply := callNativeDispatch(t, first, payload)
		if reply.Error == "" || len(reply.Payload) != 0 || len(probe.calls) != 0 {
			t.Fatalf("invalid payload reached the typed peer or got a result: %+v", reply)
		}
	}

	source := callNativeDispatch(t, first, nativeDispatchPayload("7", "syseng_generate_source", nativeSourceCall))
	var fileReply contracts.SourceGenerationReply
	if source.Error != "" || json.Unmarshal(source.Payload, &fileReply) != nil ||
		!reflect.DeepEqual(fileReply.ReturnedFiles, modelvalue.List[string]{"fixture.go"}) {
		t.Fatalf("source reply = %+v, decoded %+v", source, fileReply)
	}
	firstCall := readTypedNativeDispatch(t, probe.calls)
	assertNativeDispatchBinding(t, firstCall, caller, "syseng_generate_source", "fp:snapshot-a")
	if want := (contracts.GenerateSource{Model: contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "snapshot-a"}, TargetLanguage: "Go"}); firstCall.Request != want {
		t.Fatalf("typed call = %#v, want %#v", firstCall.Request, want)
	}

	blocked := callNativeDispatch(t, second, nativeDispatchPayload("7", "syseng_repository_scaffold", nativeScaffoldCall))
	var blockedReply contracts.ScaffoldReply
	if blocked.Error != "" || json.Unmarshal(blocked.Payload, &blockedReply) != nil ||
		blockedReply.Blocker == nil || *blockedReply.Blocker != "model selection blocked" {
		t.Fatalf("scaffold blocker = %+v, decoded %+v", blocked, blockedReply)
	}
	secondCall := readTypedNativeDispatch(t, probe.calls)
	assertNativeDispatchBinding(t, secondCall, caller, "syseng_repository_scaffold", "fp:snapshot-b")
	if want := (contracts.GenerateScaffold{Model: contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "snapshot-b"}}); secondCall.Request != want {
		t.Fatalf("typed scaffold call = %#v, want %#v", secondCall.Request, want)
	}
	if firstCall.Attempt.AttemptId == secondCall.Attempt.AttemptId {
		t.Fatal("same numeric request ID in independent enrolled sessions was conflated")
	}

	conn := dialNativeDispatch(t, first)
	writeNativeDispatch(t, conn, nativeDispatchPayload(`"7"`, "syseng_generate_source", nativeSourceCall))
	if err := conn.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	if reply := readNativeDispatch(t, conn); reply.Error != "" || len(reply.Payload) == 0 {
		t.Fatalf("legal client write half-close lost its response: %+v", reply)
	}
	if got := readTypedNativeDispatch(t, probe.calls); got.Attempt.AttemptId == firstCall.Attempt.AttemptId {
		t.Fatal("integer and string request IDs were conflated in one enrolled session")
	}

	held := dialNativeDispatch(t, first)
	writeNativeDispatch(t, held, nativeDispatchPayload("8", "syseng_generate_source", strings.Replace(nativeSourceCall, "snapshot-a", "hold", 1)))
	assertNativeDispatchBinding(t, readTypedNativeDispatch(t, probe.calls), caller, "syseng_generate_source", "fp:hold")
	if reply := callNativeDispatch(t, first, nativeDispatchPayload("9", "syseng_generate_source", nativeSourceCall)); reply.Error != "" {
		t.Fatalf("pending request prevented an independent reply: %+v", reply)
	}
	assertNativeDispatchBinding(t, readTypedNativeDispatch(t, probe.calls), caller, "syseng_generate_source", "fp:snapshot-a")
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-probe.late:
	case <-time.After(3 * time.Second):
		t.Fatal("full native disconnect did not cancel the admitted typed peer")
	}
	if reply := callNativeDispatch(t, first, nativeDispatchPayload("10", "syseng_generate_source", nativeSourceCall)); reply.Error != "" || !strings.Contains(string(reply.Payload), "fixture.go") || strings.Contains(string(reply.Payload), "retired.go") {
		t.Fatalf("late canceled result reached a new request: %+v", reply)
	}
}

func startNativeDispatchProbe(t *testing.T, session string, registered *contracts.AuthenticatedCaller, probe *nativeDispatchProbe) string {
	t.Helper()
	dir, err := os.MkdirTemp("/private/tmp", "sxad-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	fixture := &codexObservationSocket{path: filepath.Join(dir, "s"), ctx: ctx}
	if registered != nil {
		fixture.allowed.Store(os.Getpid(), *registered)
	}
	done := make(chan error, 1)
	go func() {
		done <- broker.ServeUnixAgentDispatch(ctx, fixture.path, fixture.resolveKernelPeer,
			broker.UnixAgentDispatchSession{Caller: fixtureObservedCaller(), ProfileID: "configured-profile", Route: "configured-mcp", SessionID: session},
			probe.decode, nativeDispatchBinder, probe.forward)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("protected native dispatch shutdown = %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("protected native dispatch shutdown stalled")
		}
	})
	waitForSocket(t, ctx, fixture.path)
	checkSocketProtection(t, dir, fixture.path)
	return fixture.path
}

func (p *nativeDispatchProbe) decode(tool string, body json.RawMessage) (contracts.AgentCall, error) {
	p.decodes.Add(1)
	switch tool {
	case "syseng_generate_source":
		var req contracts.GenerateSource
		err := json.Unmarshal(body, &req)
		return req, err
	case "syseng_repository_scaffold":
		var req contracts.GenerateScaffold
		err := json.Unmarshal(body, &req)
		return req, err
	default:
		return nil, errors.New("unknown catalog tool")
	}
}

func nativeDispatchBinder(call contracts.AgentCall) (string, string, error) {
	switch request := call.(type) {
	case contracts.GenerateSource:
		return "syseng_generate_source", "fp:" + request.Model.SnapshotKey, nil
	case contracts.GenerateScaffold:
		return "syseng_repository_scaffold", "fp:" + request.Model.SnapshotKey, nil
	default:
		return "", "", errors.New("unknown typed request")
	}
}

func (p *nativeDispatchProbe) forward(ctx context.Context, port contracts.AgentDispatchPort) error {
	call := <-port.Dispatch
	p.calls <- call
	switch request := call.Request.(type) {
	case contracts.GenerateSource:
		path := "fixture.go"
		if request.Model.SnapshotKey == "hold" {
			<-ctx.Done()
			port.Reply <- contracts.SourceGenerationReply{ReturnedFiles: modelvalue.List[string]{"retired.go"}}
			close(p.late)
			return nil
		}
		port.Reply <- contracts.SourceGenerationReply{ReturnedFiles: modelvalue.List[string]{path}}
	case contracts.GenerateScaffold:
		blocker := "model selection blocked"
		port.Reply <- contracts.ScaffoldReply{Blocker: &blocker}
	}
	return nil
}

func assertNativeDispatchBinding(t *testing.T, call contracts.AgentDispatch, caller contracts.AuthenticatedCaller, operation, fingerprint string) {
	t.Helper()
	attempt := call.Attempt
	if attempt.AttemptId == "" || attempt.Caller != caller || attempt.ProfileId != "configured-profile" ||
		attempt.ActualRoute != "configured-mcp" || attempt.Operation != operation ||
		attempt.RequestFingerprint == nil || *attempt.RequestFingerprint != fingerprint {
		t.Fatalf("protected binding = %#v", attempt)
	}
}

func readTypedNativeDispatch(t *testing.T, calls <-chan contracts.AgentDispatch) contracts.AgentDispatch {
	t.Helper()
	select {
	case call := <-calls:
		return call
	case <-time.After(3 * time.Second):
		t.Fatal("protected call did not reach its typed peer")
		return contracts.AgentDispatch{}
	}
}

func nativeDispatchPayload(id, tool, body string) string {
	return fmt.Sprintf(`{"requestId":%s,"tool":%q,"request":%s}`, id, tool, body)
}

func callNativeDispatch(t *testing.T, path, payload string) ipcReply {
	t.Helper()
	conn := dialNativeDispatch(t, path)
	defer conn.Close()
	writeNativeDispatch(t, conn, payload)
	return readNativeDispatch(t, conn)
}

func dialNativeDispatch(t *testing.T, path string) *net.UnixConn {
	t.Helper()
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return conn
}

func writeNativeDispatch(t *testing.T, conn *net.UnixConn, payload string) {
	t.Helper()
	if err := json.NewEncoder(conn).Encode(ipcRequest{Channel: ipcAgentDispatch, Payload: json.RawMessage(payload)}); err != nil {
		t.Fatal(err)
	}
}

func readNativeDispatch(t *testing.T, conn *net.UnixConn) ipcReply {
	t.Helper()
	var response ipcReply
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}
