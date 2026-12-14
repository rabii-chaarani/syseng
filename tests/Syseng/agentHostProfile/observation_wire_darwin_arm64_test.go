//go:build darwin && arm64

package agentHostProfile_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	agentHostProfile "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestObservationWireBindsCapturedIDsAndSourceFingerprints(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	caller := contracts.AuthenticatedCaller{
		PrincipalId: "kernel-observed-profile", ProjectId: "protected-project", Role: contracts.CallerRoleAgent,
	}
	observed := make(chan contracts.AgentAttempt, 8)
	observationPath := startObservationWireReceiver(t, ctx, caller, observed)
	sender := newObservationSender(t, observationPath)
	wire, err := agentHostProfile.NewObservationWire(sender, "codex-profile", "dispatch-session")
	if err != nil {
		t.Fatal(err)
	}

	dispatched := make(chan contracts.AgentDispatch, 4)
	dispatchPath := startObservationWireDispatchReceiver(t, ctx, caller, dispatched)
	dispatchSender := newObservationWireDispatchSender(t, dispatchPath)

	var escapedID string
	if err := json.Unmarshal([]byte(`"\u0037"`), &escapedID); err != nil {
		t.Fatal(err)
	}
	var observedIDs []string
	for _, test := range []struct {
		name        string
		id          any
		language    string
		arguments   json.RawMessage
		fingerprint string
	}{
		{
			name:        "escaped native string ID",
			id:          escapedID,
			language:    "Go",
			arguments:   json.RawMessage(`{"model":{"modelEntry":"model/client.sysml","snapshotKey":"pinned"},"targetLanguage":"Go"}`),
			fingerprint: "21ead7cd698c1e594c37cf909bba4a9fa076a8b48dd3253cd93da36565fa3223",
		},
		{
			name:        "numeric ID and explicit empty language",
			id:          int64(7),
			arguments:   json.RawMessage(`{"model":{"modelEntry":"model/client.sysml","snapshotKey":"pinned"},"targetLanguage":""}`),
			fingerprint: "156e28483b2e44897157a3377ce03e2e9ddfe6dd01caf68997e9b2d359685e8c",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := contracts.GenerateSource{
				Model:          contracts.ModelSelection{ModelEntry: "model/client.sysml", SnapshotKey: "pinned"},
				TargetLanguage: test.language,
			}
			if _, err := dispatchSender.Send(ctx, test.id, request); err != nil {
				t.Fatalf("native dispatch send: %v", err)
			}
			dispatch := receiveObservationWireDispatch(t, dispatched)
			if !reflect.DeepEqual(dispatch.Request, request) {
				t.Fatalf("native dispatch request = %#v, want %#v", dispatch.Request, request)
			}
			report, err := wire.Observe(ctx, agentHostProfile.NativeObservationCapture{
				RequestID: test.id, Operation: "syseng_generate_source", ActualRoute: "mcp",
				Arguments: test.arguments,
			})
			if err != nil {
				t.Fatalf("host observation: %v", err)
			}
			attempt := receiveObservationWireAttempt(t, observed)
			if attempt.AttemptId != dispatch.Attempt.AttemptId {
				t.Fatalf("observed ID = %q, native dispatch ID = %q", attempt.AttemptId, dispatch.Attempt.AttemptId)
			}
			observedIDs = append(observedIDs, attempt.AttemptId)
			if attempt.ProfileId != "codex-profile" || attempt.Operation != "syseng_generate_source" || attempt.ActualRoute != "mcp" {
				t.Fatalf("captured observation lost configured profile or actual call: %+v", attempt)
			}
			if attempt.Caller != caller {
				t.Fatalf("caller = %+v, want identity bound by the protected receiver: %+v", attempt.Caller, caller)
			}
			if attempt.RequestFingerprint == nil || *attempt.RequestFingerprint != test.fingerprint {
				t.Fatalf("source fingerprint = %v, want %s", attempt.RequestFingerprint, test.fingerprint)
			}
			if report.AttemptId != attempt.AttemptId {
				t.Fatalf("report ID = %q, want observed ID %q", report.AttemptId, attempt.AttemptId)
			}
		})
	}

	if observedIDs[0] == observedIDs[1] {
		t.Fatalf("integer and string IDs were conflated: %q", observedIDs[0])
	}

	fingerprint := "generic-capture-fingerprint"
	if _, err := wire.Observe(ctx, agentHostProfile.NativeObservationCapture{
		RequestID: int64(9), Operation: "inspect_workspace", ActualRoute: "native-shell",
		RequestFingerprint: &fingerprint,
	}); err != nil {
		t.Fatalf("generic host observation: %v", err)
	}
	generic := receiveObservationWireAttempt(t, observed)
	if generic.Operation != "inspect_workspace" || generic.ActualRoute != "native-shell" ||
		generic.RequestFingerprint == nil || *generic.RequestFingerprint != fingerprint {
		t.Fatalf("generic observation lost actual operation, route, or optional fingerprint: %+v", generic)
	}

	claimed := "must-be-ignored"
	invalidSource := json.RawMessage(`{"model":{"modelEntry":"model/\uD800.sysml","snapshotKey":"pinned"},"targetLanguage":"Go"}`)
	if _, err := wire.Observe(ctx, agentHostProfile.NativeObservationCapture{
		RequestID: int64(10), Operation: "syseng_generate_source", ActualRoute: "mcp-invalid",
		RequestFingerprint: &claimed, Arguments: invalidSource,
	}); err != nil {
		t.Fatalf("observe invalid source input: %v", err)
	}
	invalid := receiveObservationWireAttempt(t, observed)
	if invalid.Operation != "syseng_generate_source" || invalid.ActualRoute != "mcp-invalid" || invalid.RequestFingerprint != nil {
		t.Fatalf("invalid source arguments did not preserve the actual event without a fingerprint: %+v", invalid)
	}

	_, err = wire.Observe(ctx, agentHostProfile.NativeObservationCapture{
		RequestID: string([]byte{0xff}), Operation: "inspect_workspace", ActualRoute: "native-shell",
	})
	if err == nil {
		t.Fatal("invalid UTF-8 request ID was canonicalized")
	}
	select {
	case attempt := <-observed:
		t.Fatalf("invalid UTF-8 ID reached the protected receiver: %+v", attempt)
	default:
	}
}

func startObservationWireReceiver(t *testing.T, ctx context.Context, caller contracts.AuthenticatedCaller, observed chan<- contracts.AgentAttempt) string {
	t.Helper()
	path := observationWireSocketPath(t, "sxow-host-")
	handler := broker.NewCodexObservationHandler(func(ctx context.Context, port contracts.HostObservationPort) error {
		var attempt contracts.AgentAttempt
		select {
		case attempt = <-port.Observed:
		case <-ctx.Done():
			return ctx.Err()
		}
		observed <- attempt
		select {
		case port.Report <- contracts.AttemptReport{AttemptId: attempt.AttemptId, Decision: "observed", EffectOutcomes: modelvalue.List[string]{}}:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	done := make(chan error, 1)
	go func() {
		done <- broker.ServeUnix(ctx, path, resolveKernelCaller(caller), broker.UnixHandlers{HostObservation: handler})
	}()
	waitForProtectedSocket(t, ctx, path)
	stopObservationWireReceiver(t, done)
	return path
}

func startObservationWireDispatchReceiver(t *testing.T, ctx context.Context, caller contracts.AuthenticatedCaller, dispatched chan<- contracts.AgentDispatch) string {
	t.Helper()
	path := observationWireSocketPath(t, "sxow-dispatch-")
	session := broker.UnixAgentDispatchSession{Caller: caller, ProfileID: "codex-profile", Route: "mcp", SessionID: "dispatch-session"}
	decode := func(tool string, raw json.RawMessage) (contracts.AgentCall, error) {
		if tool != "syseng_generate_source" {
			return nil, errors.New("unexpected tool")
		}
		var request contracts.GenerateSource
		err := json.Unmarshal(raw, &request)
		return request, err
	}
	bind := func(contracts.AgentCall) (string, string, error) {
		return "syseng_generate_source", "native-fixture", nil
	}
	forward := func(ctx context.Context, port contracts.AgentDispatchPort) error {
		select {
		case call := <-port.Dispatch:
			dispatched <- call
			select {
			case port.Reply <- contracts.SourceGenerationReply{}:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	done := make(chan error, 1)
	go func() {
		done <- broker.ServeUnixAgentDispatch(ctx, path, resolveKernelCaller(caller), session, decode, bind, forward)
	}()
	waitForProtectedSocket(t, ctx, path)
	stopObservationWireReceiver(t, done)
	return path
}

func newObservationWireDispatchSender(t *testing.T, path string) *codexAdapter.AgentDispatchSender {
	t.Helper()
	dialer := &net.Dialer{}
	sender, err := codexAdapter.NewAgentDispatchSender(
		func(ctx context.Context) (net.Conn, error) { return dialer.DialContext(ctx, "unix", path) },
		func(call contracts.AgentCall) (string, json.RawMessage, error) {
			request, ok := call.(contracts.GenerateSource)
			if !ok {
				return "", nil, errors.New("unexpected native call")
			}
			encoded, err := json.Marshal(request)
			return "syseng_generate_source", encoded, err
		},
		func(_ contracts.AgentCall, raw json.RawMessage) (contracts.WorkflowReply, error) {
			var reply contracts.SourceGenerationReply
			err := json.Unmarshal(raw, &reply)
			return reply, err
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	return sender
}

func observationWireSocketPath(t *testing.T, prefix string) string {
	t.Helper()
	directory, err := os.MkdirTemp("/private/tmp", prefix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	return filepath.Join(directory, "s")
}

func stopObservationWireReceiver(t *testing.T, done <-chan error) {
	t.Helper()
	t.Cleanup(func() {
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("protected native receiver stopped with %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Error("protected native receiver did not stop")
		}
	})
}

func receiveObservationWireAttempt(t *testing.T, attempts <-chan contracts.AgentAttempt) contracts.AgentAttempt {
	t.Helper()
	select {
	case attempt := <-attempts:
		return attempt
	case <-time.After(3 * time.Second):
		t.Fatal("protected native receiver did not observe the captured attempt")
		return contracts.AgentAttempt{}
	}
}

func receiveObservationWireDispatch(t *testing.T, calls <-chan contracts.AgentDispatch) contracts.AgentDispatch {
	t.Helper()
	select {
	case call := <-calls:
		return call
	case <-time.After(3 * time.Second):
		t.Fatal("protected native dispatch receiver did not bind the request")
		return contracts.AgentDispatch{}
	}
}
