//go:build darwin && arm64

package agentHostProfile_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"

	agentHostProfile "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
	"golang.org/x/sys/unix"
)

type observationRequest struct {
	Channel string          `json:"channel"`
	Payload json.RawMessage `json:"payload"`
}

type observationReply struct {
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}

func TestObservationSenderPreservesTypedObservationAndWireBoundary(t *testing.T) {
	fingerprint := "typed-observation-fingerprint"
	emptyFingerprint := ""
	for _, test := range []struct {
		name       string
		attempt    contracts.AgentAttempt
		wantFields []string
	}{
		{
			name: "fingerprint present",
			attempt: contracts.AgentAttempt{
				Caller:             contracts.AuthenticatedCaller{PrincipalId: "must-not-cross-wire", ProjectId: "project", Role: contracts.CallerRoleEngineer},
				ProfileId:          "codex-profile-one",
				AttemptId:          "attempt-present",
				Operation:          "inspect-process",
				ActualRoute:        "native-shell",
				RequestFingerprint: &fingerprint,
			},
			wantFields: []string{"actualRoute", "attemptId", "operation", "profileId", "requestFingerprint"},
		},
		{
			name: "fingerprint present but empty",
			attempt: contracts.AgentAttempt{
				Caller:             contracts.AuthenticatedCaller{PrincipalId: "must-not-cross-wire", ProjectId: "project", Role: contracts.CallerRoleEngineer},
				ProfileId:          "codex-profile-empty-fingerprint",
				AttemptId:          "attempt-empty-fingerprint",
				Operation:          "inspect-empty-fingerprint",
				ActualRoute:        "native-shell",
				RequestFingerprint: &emptyFingerprint,
			},
			wantFields: []string{"actualRoute", "attemptId", "operation", "profileId", "requestFingerprint"},
		},
		{
			name: "fingerprint absent",
			attempt: contracts.AgentAttempt{
				Caller:      contracts.AuthenticatedCaller{PrincipalId: "also-must-not-cross-wire", ProjectId: "project", Role: contracts.CallerRoleEngineer},
				ProfileId:   "claude-profile-two",
				AttemptId:   "attempt-absent",
				Operation:   "open-resource",
				ActualRoute: "native-file-picker",
			},
			wantFields: []string{"actualRoute", "attemptId", "operation", "profileId"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			listener, socketPath := listenObservationPeer(t)
			sender := newObservationSender(t, socketPath)
			result := startSend(context.Background(), sender, test.attempt)
			conn, raw, request := acceptObservation(t, listener)
			defer conn.Close()
			assertObservedWire(t, raw, request, test.attempt, test.wantFields)

			want := contracts.AttemptReport{
				AttemptId:      test.attempt.AttemptId,
				Decision:       "blocked: required host tool unavailable",
				EffectOutcomes: modelvalue.List[string]{"checked", "blocked", "checked"},
			}
			writeObservationReply(t, conn, observationReply{Payload: mustJSON(t, want)})
			if got := awaitSend(t, result); got.err != nil || !reflect.DeepEqual(got.report, want) {
				t.Fatalf("sender report = %+v, error = %v, want ordered blocker report %+v", got.report, got.err, want)
			}
		})
	}
}

func TestObservationSenderAcceptsEmptyEffectOutcomes(t *testing.T) {
	listener, socketPath := listenObservationPeer(t)
	sender := newObservationSender(t, socketPath)
	attempt := contracts.AgentAttempt{ProfileId: "profile", AttemptId: "empty-outcomes", Operation: "read", ActualRoute: "filesystem"}
	result := startSend(context.Background(), sender, attempt)
	conn, raw, request := acceptObservation(t, listener)
	defer conn.Close()
	assertObservedWire(t, raw, request, attempt, []string{"actualRoute", "attemptId", "operation", "profileId"})
	want := contracts.AttemptReport{AttemptId: attempt.AttemptId, Decision: "observed", EffectOutcomes: modelvalue.List[string]{}}
	writeObservationReply(t, conn, observationReply{Payload: mustJSON(t, want)})
	if got := awaitSend(t, result); got.err != nil || !reflect.DeepEqual(got.report, want) {
		t.Fatalf("empty outcome report = %+v with error %v, want %+v", got.report, got.err, want)
	}
}

func TestObservationSenderPreservesEmptyEffectOutcomeString(t *testing.T) {
	listener, socketPath := listenObservationPeer(t)
	sender := newObservationSender(t, socketPath)
	attempt := contracts.AgentAttempt{ProfileId: "profile", AttemptId: "empty-outcome-string", Operation: "read", ActualRoute: "filesystem"}
	result := startSend(context.Background(), sender, attempt)
	conn, raw, request := acceptObservation(t, listener)
	defer conn.Close()
	assertObservedWire(t, raw, request, attempt, []string{"actualRoute", "attemptId", "operation", "profileId"})
	want := contracts.AttemptReport{AttemptId: attempt.AttemptId, Decision: "observed", EffectOutcomes: modelvalue.List[string]{""}}
	writeObservationReply(t, conn, observationReply{Payload: mustJSON(t, want)})
	if got := awaitSend(t, result); got.err != nil || !reflect.DeepEqual(got.report, want) {
		t.Fatalf("empty-string outcome report = %+v with error %v, want %+v", got.report, got.err, want)
	}
}

func TestObservationSenderKeepsOverlappingSameIDCallsAndLateReportsIsolated(t *testing.T) {
	listener, socketPath := listenObservationPeer(t)
	sender := newObservationSender(t, socketPath)
	firstCtx, cancelFirst := context.WithCancel(context.Background())
	defer cancelFirst()
	firstAttempt := contracts.AgentAttempt{ProfileId: "codex", AttemptId: "same-attempt", Operation: "held-first", ActualRoute: "shell"}
	secondAttempt := contracts.AgentAttempt{ProfileId: "codex", AttemptId: "same-attempt", Operation: "finish-second", ActualRoute: "editor"}
	first := startSend(firstCtx, sender, firstAttempt)
	firstConn, firstRaw, firstRequest := acceptObservation(t, listener)
	defer firstConn.Close()
	assertObservedWire(t, firstRaw, firstRequest, firstAttempt, []string{"actualRoute", "attemptId", "operation", "profileId"})

	second := startSend(context.Background(), sender, secondAttempt)
	secondConn, secondRaw, secondRequest := acceptObservation(t, listener)
	defer secondConn.Close()
	assertObservedWire(t, secondRaw, secondRequest, secondAttempt, []string{"actualRoute", "attemptId", "operation", "profileId"})

	cancelFirst()
	if got := awaitSend(t, first); !errors.Is(got.err, context.Canceled) {
		t.Fatalf("first call after cancellation = %+v, want context cancellation", got)
	}
	// The canceled connection receives its own late same-ID report while the second call waits.
	_ = json.NewEncoder(firstConn).Encode(observationReply{Payload: mustJSON(t, contracts.AttemptReport{
		AttemptId: "same-attempt", Decision: "late-first-receipt",
	})})
	want := contracts.AttemptReport{AttemptId: "same-attempt", Decision: "receipt-for-second", EffectOutcomes: modelvalue.List[string]{"second"}}
	writeObservationReply(t, secondConn, observationReply{Payload: mustJSON(t, want)})
	if got := awaitSend(t, second); got.err != nil || !reflect.DeepEqual(got.report, want) {
		t.Fatalf("second same-ID call received %+v with error %v, want its distinct receipt %+v", got.report, got.err, want)
	}
}

func TestObservationSenderReturnsIndependentReportsForOverlappingSameIDCalls(t *testing.T) {
	listener, socketPath := listenObservationPeer(t)
	sender := newObservationSender(t, socketPath)
	firstAttempt := contracts.AgentAttempt{ProfileId: "codex", AttemptId: "shared-id", Operation: "first-operation", ActualRoute: "route-one"}
	secondAttempt := contracts.AgentAttempt{ProfileId: "codex", AttemptId: "shared-id", Operation: "second-operation", ActualRoute: "route-two"}
	first := startSend(context.Background(), sender, firstAttempt)
	firstConn, firstRaw, firstRequest := acceptObservation(t, listener)
	defer firstConn.Close()
	assertObservedWire(t, firstRaw, firstRequest, firstAttempt, []string{"actualRoute", "attemptId", "operation", "profileId"})
	second := startSend(context.Background(), sender, secondAttempt)
	secondConn, secondRaw, secondRequest := acceptObservation(t, listener)
	defer secondConn.Close()
	assertObservedWire(t, secondRaw, secondRequest, secondAttempt, []string{"actualRoute", "attemptId", "operation", "profileId"})

	firstReport := contracts.AttemptReport{AttemptId: "shared-id", Decision: "receipt-for-first", EffectOutcomes: modelvalue.List[string]{"first"}}
	secondReport := contracts.AttemptReport{AttemptId: "shared-id", Decision: "receipt-for-second", EffectOutcomes: modelvalue.List[string]{"second"}}
	writeObservationReply(t, secondConn, observationReply{Payload: mustJSON(t, secondReport)})
	writeObservationReply(t, firstConn, observationReply{Payload: mustJSON(t, firstReport)})
	if got := awaitSend(t, first); got.err != nil || !reflect.DeepEqual(got.report, firstReport) {
		t.Fatalf("first same-ID call received %+v with error %v, want %+v", got.report, got.err, firstReport)
	}
	if got := awaitSend(t, second); got.err != nil || !reflect.DeepEqual(got.report, secondReport) {
		t.Fatalf("second same-ID call received %+v with error %v, want %+v", got.report, got.err, secondReport)
	}
}

func TestObservationSenderRejectsWireFailures(t *testing.T) {
	for _, test := range []struct {
		name  string
		write func(*testing.T, *net.UnixConn, string)
	}{
		{
			name: "broker refusal",
			write: func(t *testing.T, conn *net.UnixConn, _ string) {
				writeObservationReply(t, conn, observationReply{Error: "channel did not return a valid reply"})
			},
		},
		{
			name: "malformed report payload",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				_, _ = conn.Write([]byte(`{"payload":"not-an-attempt-report"}` + "\n"))
			},
		},
		{
			name: "mismatched attempt ID",
			write: func(t *testing.T, conn *net.UnixConn, _ string) {
				writeObservationReply(t, conn, observationReply{Payload: mustJSON(t, contracts.AttemptReport{AttemptId: "other-attempt", Decision: "approved"})})
			},
		},
		{
			name: "missing decision",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","effectOutcomes":[]}}`)
			},
		},
		{
			name: "missing effect outcomes",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed"}}`)
			},
		},
		{
			name: "null effect outcomes",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":null}}`)
			},
		},
		{
			name: "null effect outcome item",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[null]}}`)
			},
		},
		{
			name: "duplicate report member",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[],"effectOutcomes":[]}}`)
			},
		},
		{
			name: "case alias report member",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","Decision":"allowed","effectOutcomes":[]}}`)
			},
		},
		{
			name: "unknown report member",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[],"extra":true}}`)
			},
		},
		{
			name: "trailing report value",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[]} {}}`)
			},
		},
		{
			name: "duplicate envelope member",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[]},"payload":{}}`)
			},
		},
		{
			name: "case alias envelope member",
			write: func(t *testing.T, conn *net.UnixConn, _ string) {
				writeRawObservationReply(t, conn, `{"Payload":{"attemptId":"faulted-attempt","decision":"allowed","effectOutcomes":[]}}`)
			},
		},
		{
			name: "unknown envelope member",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[]},"extra":true}`)
			},
		},
		{
			name:  "missing envelope member",
			write: func(t *testing.T, conn *net.UnixConn, _ string) { writeRawObservationReply(t, conn, `{}`) },
		},
		{
			name: "both envelope branches",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[]},"error":"refused"}`)
			},
		},
		{
			name: "payload plus empty error member",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[]},"error":""}`)
			},
		},
		{
			name: "payload plus null error member",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[]},"error":null}`)
			},
		},
		{
			name: "trailing envelope value",
			write: func(t *testing.T, conn *net.UnixConn, id string) {
				writeRawObservationReply(t, conn, `{"payload":{"attemptId":"`+id+`","decision":"allowed","effectOutcomes":[]} {}`)
			},
		},
		{
			name:  "EOF before reply",
			write: func(_ *testing.T, conn *net.UnixConn, _ string) { _ = conn.Close() },
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			listener, socketPath := listenObservationPeer(t)
			sender := newObservationSender(t, socketPath)
			attempt := contracts.AgentAttempt{ProfileId: "codex", AttemptId: "faulted-attempt", Operation: "tool-call", ActualRoute: "mcp"}
			result := startSend(context.Background(), sender, attempt)
			conn, raw, request := acceptObservation(t, listener)
			assertObservedWire(t, raw, request, attempt, []string{"actualRoute", "attemptId", "operation", "profileId"})
			test.write(t, conn, attempt.AttemptId)
			_ = conn.Close()
			if got := awaitSend(t, result); got.err == nil {
				t.Fatalf("sender accepted invalid peer response: %+v", got)
			}
		})
	}
}

func TestObservationSenderPassesContextToProtectedConnector(t *testing.T) {
	called := make(chan context.Context, 1)
	sender := newObservationSenderWithConnector(t, func(ctx context.Context) (net.Conn, error) {
		called <- ctx
		<-ctx.Done()
		return nil, ctx.Err()
	})
	ctx, cancel := context.WithCancel(context.Background())
	result := startSend(ctx, sender, contracts.AgentAttempt{AttemptId: "cancel-dial"})
	if got := <-called; got != ctx {
		t.Fatal("sender did not pass the caller context to its connector")
	}
	cancel()
	if got := awaitSend(t, result); !errors.Is(got.err, context.Canceled) {
		t.Fatalf("connector cancellation result = %v, want context.Canceled", got.err)
	}
}

func TestObservationSenderInteroperatesWithProtectedBroker(t *testing.T) {
	directory, err := os.MkdirTemp("/private/tmp", "sxho-real-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	socketPath := filepath.Join(directory, "b")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	caller := contracts.AuthenticatedCaller{PrincipalId: "kernel-bound-profile", ProjectId: "protected-project", Role: contracts.CallerRoleAgent}
	observed := make(chan contracts.AgentAttempt, 1)
	wantReport := contracts.AttemptReport{
		AttemptId: "real-broker-attempt", Decision: "blocked: tool prerequisite unavailable",
		EffectOutcomes: modelvalue.List[string]{"checked", "blocked", "checked"},
	}
	handler := broker.NewCodexObservationHandler(func(ctx context.Context, port contracts.HostObservationPort) error {
		var attempt contracts.AgentAttempt
		select {
		case attempt = <-port.Observed:
		case <-ctx.Done():
			return ctx.Err()
		}
		observed <- attempt
		select {
		case port.Report <- wantReport:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	done := make(chan error, 1)
	go func() {
		done <- broker.ServeUnix(ctx, socketPath, resolveKernelCaller(caller), broker.UnixHandlers{HostObservation: handler})
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("protected broker stopped: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("protected broker did not stop")
		}
	})
	waitForProtectedSocket(t, ctx, socketPath)
	sender := newObservationSender(t, socketPath)
	fingerprint := "real-broker-fingerprint"
	attempt := contracts.AgentAttempt{
		Caller:    contracts.AuthenticatedCaller{PrincipalId: "forged", ProjectId: "forged", Role: contracts.CallerRoleEngineer},
		ProfileId: "host-profile-id", AttemptId: wantReport.AttemptId, Operation: "inspect-process",
		ActualRoute: "native-shell", RequestFingerprint: &fingerprint,
	}
	gotReport, err := sender.Send(ctx, attempt)
	if err != nil {
		t.Fatal(err)
	}
	wantAttempt := attempt
	wantAttempt.Caller = caller
	select {
	case gotAttempt := <-observed:
		if !reflect.DeepEqual(gotAttempt, wantAttempt) {
			t.Fatalf("typed broker observation = %+v, want kernel-bound profile and event %+v", gotAttempt, wantAttempt)
		}
	case <-ctx.Done():
		t.Fatal("protected broker did not observe the host profile attempt")
	}
	if !reflect.DeepEqual(gotReport, wantReport) {
		t.Fatalf("typed broker report = %+v, want %+v", gotReport, wantReport)
	}
}

type sendResult struct {
	report contracts.AttemptReport
	err    error
}

func startSend(ctx context.Context, sender agentHostProfile.ObservationSender, attempt contracts.AgentAttempt) <-chan sendResult {
	done := make(chan sendResult, 1)
	go func() {
		report, err := sender.Send(ctx, attempt)
		done <- sendResult{report: report, err: err}
	}()
	return done
}

func listenObservationPeer(t *testing.T) (*net.UnixListener, string) {
	t.Helper()
	directory, err := os.MkdirTemp("/private/tmp", "sxho-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	socketPath := filepath.Join(directory, "s")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socketPath, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener, socketPath
}

func acceptObservation(t *testing.T, listener *net.UnixListener) (*net.UnixConn, []byte, observationRequest) {
	t.Helper()
	if err := listener.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	raw, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var request observationRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		t.Fatalf("decode captured host-observation request: %v; wire=%q", err, raw)
	}
	return conn, raw, request
}

func assertObservedWire(t *testing.T, raw []byte, request observationRequest, want contracts.AgentAttempt, wantPayloadFields []string) {
	t.Helper()
	if request.Channel != "host.observation" {
		t.Fatalf("wire channel = %q, want host.observation; wire=%q", request.Channel, raw)
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	if got := sortedFields(envelope); !reflect.DeepEqual(got, []string{"channel", "payload"}) {
		t.Fatalf("wire envelope fields = %v, want only channel/payload", got)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(request.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if got := sortedFields(payload); !reflect.DeepEqual(got, wantPayloadFields) {
		t.Fatalf("wire observation fields = %v, want %v; wire=%s", got, wantPayloadFields, raw)
	}
	var got contracts.AgentAttempt
	if err := json.Unmarshal(request.Payload, &got); err != nil {
		t.Fatal(err)
	}
	want.Caller = contracts.AuthenticatedCaller{}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("wire observation = %+v, want %+v; wire=%s", got, want, raw)
	}
}

func sortedFields(fields map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func writeObservationReply(t *testing.T, conn *net.UnixConn, reply any) {
	t.Helper()
	if err := json.NewEncoder(conn).Encode(reply); err != nil {
		t.Fatal(err)
	}
}

func mustJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func awaitSend(t *testing.T, done <-chan sendResult) sendResult {
	t.Helper()
	select {
	case result := <-done:
		return result
	case <-time.After(5 * time.Second):
		t.Fatal("observation sender did not complete")
		return sendResult{}
	}
}

func newObservationSender(t *testing.T, socketPath string) agentHostProfile.ObservationSender {
	dialer := &net.Dialer{}
	return newObservationSenderWithConnector(t, func(ctx context.Context) (net.Conn, error) {
		return dialer.DialContext(ctx, "unix", socketPath)
	})
}

func newObservationSenderWithConnector(t *testing.T, connector func(context.Context) (net.Conn, error)) agentHostProfile.ObservationSender {
	t.Helper()
	sender, err := agentHostProfile.NewObservationSender(agentHostProfile.ProtectedConnector(connector))
	if err != nil {
		t.Fatal(err)
	}
	return sender
}

func writeRawObservationReply(t *testing.T, conn *net.UnixConn, raw string) {
	t.Helper()
	if _, err := conn.Write([]byte(raw + "\n")); err != nil {
		t.Fatal(err)
	}
}

func waitForProtectedSocket(t *testing.T, ctx context.Context, path string) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSocket != 0 && info.Mode().Perm() == 0o600 {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("protected broker socket did not become ready: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}

func resolveKernelCaller(want contracts.AuthenticatedCaller) func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) {
	return func(ctx context.Context, conn *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		if err := ctx.Err(); err != nil {
			return contracts.AuthenticatedCaller{}, err
		}
		raw, err := conn.SyscallConn()
		if err != nil {
			return contracts.AuthenticatedCaller{}, err
		}
		var credentials *unix.Xucred
		var pid int
		var socketErr error
		if err := raw.Control(func(fd uintptr) {
			credentials, socketErr = unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
			if socketErr == nil {
				pid, socketErr = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
			}
		}); err != nil {
			return contracts.AuthenticatedCaller{}, err
		}
		if socketErr != nil || credentials == nil || credentials.Uid != uint32(os.Geteuid()) || pid != os.Getpid() {
			return contracts.AuthenticatedCaller{}, errors.New("kernel peer identity did not match this profile process")
		}
		return want, nil
	}
}
