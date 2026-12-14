//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type recordedAgentDispatchConn struct {
	net.Conn
	request  bytes.Buffer
	response bytes.Buffer
}

func (c *recordedAgentDispatchConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.request.Write(p[:n])
	return n, err
}

func (c *recordedAgentDispatchConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.response.Write(p[:n])
	return n, err
}

func TestMCPDispatchSenderUsesProtectedNativeReceiver(t *testing.T) {
	probe := &nativeDispatchProbe{calls: make(chan contracts.AgentDispatch, 12), late: make(chan struct{})}
	caller := fixtureObservedCaller()
	first := startNativeDispatchProbe(t, "agent-session-a", &caller, probe)
	second := startNativeDispatchProbe(t, "agent-session-b", &caller, probe)
	recordings := make(chan *recordedAgentDispatchConn, 8)
	sender := dispatchClientFor(t, first, recordings)
	other := dispatchClientFor(t, second, recordings)
	source := contracts.GenerateSource{
		Model:          contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "snapshot-a"},
		TargetLanguage: "Go",
	}
	scaffold := contracts.GenerateScaffold{
		Model: contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "snapshot-b"},
	}
	const largestID int64 = 9223372036854775807
	reply, err := sender.Send(t.Context(), largestID, source)
	got, ok := reply.(contracts.SourceGenerationReply)
	if err != nil || !ok || len(got.ReturnedFiles) != 1 || got.ReturnedFiles[0] != "fixture.go" {
		t.Fatalf("typed source reply = %#v, %v", reply, err)
	}
	firstCall := readTypedNativeDispatch(t, probe.calls)
	assertNativeDispatchBinding(t, firstCall, caller, "syseng_generate_source", "fp:snapshot-a")
	assertCapturedAgentDispatch(t, <-recordings, "9223372036854775807", "syseng_generate_source", nativeSourceCall)

	reply, err = other.Send(t.Context(), largestID, scaffold)
	blocker, ok := reply.(contracts.ScaffoldReply)
	if err != nil || !ok || blocker.Blocker == nil || *blocker.Blocker != "model selection blocked" {
		t.Fatalf("modeled blocker did not transit as a typed reply: %#v, %v", reply, err)
	}
	secondCall := readTypedNativeDispatch(t, probe.calls)
	assertNativeDispatchBinding(t, secondCall, caller, "syseng_repository_scaffold", "fp:snapshot-b")
	assertCapturedAgentDispatch(t, <-recordings, "9223372036854775807", "syseng_repository_scaffold", nativeScaffoldCall)
	if firstCall.Attempt.AttemptId == secondCall.Attempt.AttemptId {
		t.Fatal("one local ID became the same attempt across separate enrolled sessions")
	}

	hold := source
	hold.Model.SnapshotKey = "hold"
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		late, err := sender.Send(ctx, "same-id", hold)
		if late != nil {
			finished <- errors.New("canceled invocation returned a reply")
			return
		}
		finished <- err
	}()
	assertNativeDispatchBinding(t, readTypedNativeDispatch(t, probe.calls), caller, "syseng_generate_source", "fp:hold")
	<-recordings
	reply, err = other.Send(t.Context(), "same-id", scaffold)
	if blocked, ok := reply.(contracts.ScaffoldReply); err != nil || !ok || blocked.Blocker == nil {
		t.Fatalf("overlapping invocation received another result: %#v, %v", reply, err)
	}
	assertNativeDispatchBinding(t, readTypedNativeDispatch(t, probe.calls), caller, "syseng_repository_scaffold", "fp:snapshot-b")
	assertCapturedAgentDispatch(t, <-recordings, `"same-id"`, "syseng_repository_scaffold", nativeScaffoldCall)
	cancel()
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled invocation returned %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("sender did not stop its own protected call")
	}
	select {
	case <-probe.late:
	case <-time.After(3 * time.Second):
		t.Fatal("broker did not observe the canceled invocation's disconnect")
	}
	reply, err = sender.Send(t.Context(), "after-cancel", source)
	if later, ok := reply.(contracts.SourceGenerationReply); err != nil || !ok || len(later.ReturnedFiles) != 1 || later.ReturnedFiles[0] != "fixture.go" {
		t.Fatalf("late canceled reply leaked into a fresh call: %#v, %v", reply, err)
	}
}

func dispatchClientFor(t *testing.T, path string, recordings chan<- *recordedAgentDispatchConn) *codexadapter.AgentDispatchSender {
	t.Helper()
	connect := func(ctx context.Context) (net.Conn, error) {
		conn, err := new(net.Dialer).DialContext(ctx, "unix", path)
		if err != nil || recordings == nil {
			return conn, err
		}
		recorded := &recordedAgentDispatchConn{Conn: conn}
		recordings <- recorded
		return recorded, nil
	}
	sender, err := codexadapter.NewAgentDispatchSender(connect, encodeDispatchClientFixture, decodeDispatchClientFixture)
	if err != nil {
		t.Fatal(err)
	}
	return sender
}

func encodeDispatchClientFixture(call contracts.AgentCall) (string, json.RawMessage, error) {
	operation, _, err := nativeDispatchBinder(call)
	if err != nil {
		return "", nil, err
	}
	body, err := json.Marshal(call)
	return operation, body, err
}

func decodeDispatchClientFixture(call contracts.AgentCall, payload json.RawMessage) (contracts.WorkflowReply, error) {
	switch call.(type) {
	case contracts.GenerateSource:
		var reply contracts.SourceGenerationReply
		if err := json.Unmarshal(payload, &reply); err != nil || len(reply.ReturnedFiles) != 1 {
			return nil, errors.New("not a typed source reply")
		}
		return reply, nil
	case contracts.GenerateScaffold:
		var reply contracts.ScaffoldReply
		if err := json.Unmarshal(payload, &reply); err != nil || reply.Blocker == nil {
			return nil, errors.New("not a typed scaffold blocker")
		}
		return reply, nil
	default:
		return nil, errors.New("unknown typed dispatch reply")
	}
}

func assertCapturedAgentDispatch(t *testing.T, actual *recordedAgentDispatchConn, id, tool, body string) {
	t.Helper()
	locals := actual.request.Bytes()
	if !bytes.HasSuffix(locals, []byte("\n")) || !bytes.HasSuffix(actual.response.Bytes(), []byte("\n")) {
		t.Fatalf("native request or response lacked its line delimiter: %q / %q", locals, actual.response.String())
	}
	var frame map[string]json.RawMessage
	if err := json.Unmarshal(locals, &frame); err != nil || len(frame) != 2 || string(frame["channel"]) != `"agent.dispatch"` {
		t.Fatalf("native outer request differed from channel/payload: %s", locals)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(frame["payload"], &payload); err != nil || len(payload) != 3 ||
		string(payload["requestId"]) != id || string(payload["tool"]) != `"`+tool+`"` ||
		strings.TrimSpace(string(payload["request"])) != body {
		t.Fatalf("native payload changed its local identity, typed fields or authority: %s", frame["payload"])
	}
}
