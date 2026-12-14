//go:build darwin && arm64 && syseng_native_egress_test

// This fixture is overlaid into the broker tests to exercise its private native
// writer without exporting an alternate dispatch entry.
package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/unix"
)

func egressSocketPair(t *testing.T) (*net.UnixConn, *net.UnixConn) {
	t.Helper()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.SetsockoptInt(fds[0], unix.SOL_SOCKET, unix.SO_SNDBUF, 4096); err != nil {
		unix.Close(fds[0])
		unix.Close(fds[1])
		t.Fatal(err)
	}
	toConn := func(fd int) *net.UnixConn {
		file := os.NewFile(uintptr(fd), "uc05 native verification")
		defer file.Close()
		conn, err := net.FileConn(file)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn.(*net.UnixConn)
	}
	return toConn(fds[0]), toConn(fds[1])
}

func TestNativeSourcePartialWriteIsTerminalInsideRealPolicyFence(t *testing.T) {
	server, client := egressSocketPair(t)
	session, endSession := context.WithTimeout(t.Context(), 4*time.Second)
	defer endSession()
	ctx, endWrite := context.WithTimeout(session, time.Second)
	defer endWrite()
	cfg := projectrecords.CurrentAttemptPolicyConfig{
		Caller:    contracts.AuthenticatedCaller{PrincipalId: "agent", ProjectId: "project", Role: contracts.CallerRoleAgent},
		Operation: nativeGoSourceTool, PolicyRevision: "first", Workflow: "source", Step: "build", RequiredTool: nativeGoSourceTool,
		RequiredStep: "build", StepPermits: true,
	}
	path := filepath.Join(t.TempDir(), "records.sqlite")
	open := func() *projectrecords.PolicyStore {
		store, err := projectrecords.OpenPolicyStore(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		if err := store.InitializeCurrentPolicies(t.Context(), []projectrecords.CurrentAttemptPolicyConfig{cfg}); err != nil {
			t.Fatal(err)
		}
		return store
	}
	policy, writer := open(), open()
	admitted, stopRecords := admitEgressSource(t, ctx, policy, cfg)
	defer stopRecords()
	staged := stageEgressSource(t, strings.Repeat("a", 2<<20))
	entered, completed := make(chan struct{}), make(chan nativeEgressResult, 1)
	go runBoundEgress(ctx, server, policy, cfg.Caller, admitted, staged, entered, completed)
	select {
	case <-entered:
	case result := <-completed:
		t.Fatalf("fenced write did not start: %v", result.err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	conflict, stop := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer stop()
	changed := cfg
	changed.PolicyRevision, changed.StepPermits = "next", false
	if err := writer.UpdateCurrentPolicy(conflict, changed); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("writer crossed the real SQLite fence during socket output: %v", err)
	}
	result := <-completed
	if result.err == nil || result.writer == nil || !result.writer.attempted || result.writer.confirmed {
		t.Fatalf("blocked protected write did not settle as unconfirmed: %+v", result)
	}
	proof := admitted.Evidence()
	if proof.AdmittedRevision != cfg.PolicyRevision || proof.CurrentRevision != cfg.PolicyRevision ||
		!proof.Write.Attempted || proof.Write.Confirmed {
		t.Fatalf("Gateway lost the uncertain native disposition: %+v", proof)
	}
	<-ctx.Done()
	readCtx, finishRead := context.WithTimeout(t.Context(), time.Second)
	defer finishRead()
	deadline, _ := readCtx.Deadline()
	if err := client.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	frame, err := io.ReadAll(client)
	if err != nil {
		t.Fatal(err)
	}
	if len(frame) == 0 || bytes.Contains(frame, []byte(`"error":`)) || bytes.ContainsRune(frame, '\n') {
		t.Fatalf("partial protected write emitted %d bytes or a fallback frame", len(frame))
	}
	slot := &codexAttemptSlot{ctx: session, dispatchCtx: ctx, report: make(chan contracts.AttemptReport, 1)}
	observer := startEgressObserver(t, session, slot)
	report := contracts.AttemptReport{AttemptId: "native-id", Decision: "passed"}
	if err := reportSettledNativeSourceAttempt(slot, report, result.writer, time.Second); err != nil {
		t.Fatalf("unconfirmed egress lost its report after the write deadline: %v", err)
	}
	observed := readEgressReport(t, observer)
	if observed.AttemptId != report.AttemptId || observed.Decision != "passed" || len(observed.EffectOutcomes) != 0 {
		t.Fatalf("observer reported unconfirmed output as a produced effect: %+v", observed)
	}
	if err := writer.UpdateCurrentPolicy(t.Context(), changed); err != nil {
		t.Fatalf("SQLite writer could not recover after terminal egress: %v", err)
	}
	replayed := false
	_, err = admitted.PublishNative(session, staged, policy, func(context.Context, []byte) (operationgateway.SourceWriteDisposition, error) {
		replayed = true
		return operationgateway.SourceWriteDisposition{Attempted: true, Confirmed: true}, nil
	})
	if err == nil || replayed {
		t.Fatalf("terminal partial delivery replay reached the writer: %t, %v", replayed, err)
	}
}

type nativeEgressResult struct {
	writer *nativeSourceWriter
	err    error
}

func runBoundEgress(ctx context.Context, conn *net.UnixConn, store *projectrecords.PolicyStore, caller contracts.AuthenticatedCaller,
	admitted *operationgateway.SourcePublication, staged *brokercontracts.StagedWorkflowResult, entered chan<- struct{}, completed chan<- nativeEgressResult) {
	defer conn.Close()
	var result nativeEgressResult
	writeUnixSourceReply(ctx, conn, func(request context.Context, _ contracts.AuthenticatedCaller, _ json.RawMessage) (json.RawMessage, error) {
		writer := request.Value(nativeSourceWriterKey{}).(*nativeSourceWriter)
		result.writer = writer
		_, result.err = admitted.PublishNative(request, staged, store, func(fenced context.Context, payload []byte) (operationgateway.SourceWriteDisposition, error) {
			close(entered)
			err := writer.write(fenced, payload)
			return operationgateway.SourceWriteDisposition{Attempted: writer.attempted, Confirmed: writer.confirmed}, err
		})
		writer.publication = admitted.Evidence()
		return nil, result.err
	}, caller, nil)
	completed <- result
}

func TestNativeSourceReportCanFollowNormalDispatcherClose(t *testing.T) {
	dispatch, adapter := egressSocketPair(t)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	dispatchCtx, stop, err := superviseUnixRequest(ctx, dispatch)
	if stop != nil {
		defer stop()
	}
	if err != nil {
		t.Fatal(err)
	}
	writer := &nativeSourceWriter{conn: dispatch, peer: dispatchCtx}
	if err := writer.write(dispatchCtx, []byte(`{"files":[]}`)); err != nil {
		t.Fatal(err)
	}
	var released unixReply
	if err := json.NewDecoder(adapter).Decode(&released); err != nil || string(released.Payload) != `{"files":[]}` {
		t.Fatalf("observation test did not fully release dispatch frame: %+v %v", released, err)
	}
	if err := adapter.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-dispatchCtx.Done():
	case <-ctx.Done():
		t.Fatal("normal adapter close did not terminate the request socket")
	}

	slot := &codexAttemptSlot{ctx: ctx, dispatchCtx: dispatchCtx, report: make(chan contracts.AttemptReport, 1)}
	observer := startEgressObserver(t, ctx, slot)
	report := contracts.AttemptReport{AttemptId: "native-id", Decision: "passed", EffectOutcomes: []string{"effect produced"}}
	if err := reportSettledNativeSourceAttempt(slot, report, writer, time.Second); err != nil {
		t.Fatalf("confirmed write lost its report after adapter close: %v", err)
	}
	seen := readEgressReport(t, observer)
	if seen.AttemptId != report.AttemptId || seen.Decision != "passed" ||
		len(seen.EffectOutcomes) != 1 || seen.EffectOutcomes[0] != "effect produced" {
		t.Fatalf("independent native report %+v", seen)
	}
}

func TestNativeSourceRejectsKnownDispatcherCloseBeforeWrite(t *testing.T) {
	dispatch, adapter := egressSocketPair(t)
	work, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	peer, stop, err := superviseUnixRequest(work, dispatch)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if err := adapter.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-peer.Done():
	case <-work.Done():
		t.Fatal("native peer closure was not observed")
	}
	writer := &nativeSourceWriter{conn: dispatch, peer: peer}
	if err := writer.write(work, []byte(`{"files":[]}`)); !errors.Is(err, context.Canceled) || writer.attempted {
		t.Fatalf("closed peer reached native write: %v, attempted %t", err, writer.attempted)
	}
}

func TestNativeSourceRejectsKnownObserverCloseBeforeWrite(t *testing.T) {
	dispatch, _ := egressSocketPair(t)
	brokerHost, host := egressSocketPair(t)
	work, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	observed, stop, err := superviseUnixRequest(work, brokerHost)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if err := host.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-observed.Done():
	case <-work.Done():
		t.Fatal("native observer closure was not observed")
	}
	writer := &nativeSourceWriter{conn: dispatch, peer: work, observer: observed}
	if err := writer.write(work, []byte(`{"files":[]}`)); !errors.Is(err, context.Canceled) || writer.attempted {
		t.Fatalf("closed observer reached native write: %v, attempted %t", err, writer.attempted)
	}
}

func TestNativeSourcePairTimeoutAndDispatchRespectTheSameSlot(t *testing.T) {
	t.Run("timeout first", func(t *testing.T) {
		routes := &CodexAttemptRoutes{lifetime: t.Context(), slots: make(map[string]*codexAttemptSlot)}
		attempt := contracts.AgentAttempt{AttemptId: "native-id"}
		slot, err := routes.registerObservation(codexObservedAttempt{attempt: attempt, ctx: t.Context()})
		if err != nil || !routes.retireUnpairedAttempt(attempt.AttemptId, slot) {
			t.Fatalf("unpaired slot did not retire: %v", err)
		}
		if _, err := routes.registerDispatch(t.Context(), attempt); err == nil {
			t.Fatal("dispatch regained an already retired slot")
		}
	})
	t.Run("dispatch first", func(t *testing.T) {
		routes := &CodexAttemptRoutes{lifetime: t.Context(), slots: make(map[string]*codexAttemptSlot)}
		attempt := contracts.AgentAttempt{AttemptId: "native-id"}
		slot, err := routes.registerObservation(codexObservedAttempt{attempt: attempt, ctx: t.Context()})
		if err != nil {
			t.Fatal(err)
		}
		paired, err := routes.registerDispatch(t.Context(), attempt)
		if err != nil || paired != slot || routes.retireUnpairedAttempt(attempt.AttemptId, slot) || slot.ctx.Err() != nil {
			t.Fatalf("timeout retired an already paired slot: %v", err)
		}
	})
}

func startEgressObserver(t *testing.T, ctx context.Context, slot *codexAttemptSlot) *net.UnixConn {
	t.Helper()
	host, observer := egressSocketPair(t)
	created := make(chan *codexObservationWrite, 1)
	go writeUnixHandlerReply(ctx, host, func(observation context.Context, _ contracts.AuthenticatedCaller, _ json.RawMessage) (json.RawMessage, error) {
		written := observation.Value(codexObservationWriteKey{}).(*codexObservationWrite)
		created <- written
		reports := make(chan contracts.AttemptReport, 1)
		if err := slot.reportObservation(observation, reports, written); err != nil {
			return nil, err
		}
		return json.Marshal(<-reports)
	}, contracts.AuthenticatedCaller{}, unixRequest{Channel: "host.observation"})
	select {
	case receipt := <-created:
		slot.observation = &codexObservedAttempt{ctx: ctx, written: receipt}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	return observer
}

func readEgressReport(t *testing.T, observer *net.UnixConn) contracts.AttemptReport {
	t.Helper()
	var envelope unixReply
	if err := json.NewDecoder(observer).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	var seen contracts.AttemptReport
	if err := json.Unmarshal(envelope.Payload, &seen); err != nil {
		t.Fatalf("invalid independent native report: %v", err)
	}
	return seen
}

func TestNativeSourcePolicyCommitAfterStageSuppressesActualWirePayload(t *testing.T) {
	server, client := egressSocketPair(t)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	cfg := projectrecords.CurrentAttemptPolicyConfig{
		Caller:    contracts.AuthenticatedCaller{PrincipalId: "agent", ProjectId: "project", Role: contracts.CallerRoleAgent},
		Operation: nativeGoSourceTool, PolicyRevision: "admitted", Workflow: "source", Step: "build", RequiredTool: nativeGoSourceTool,
		RequiredStep: "build", StepPermits: true,
	}
	path := filepath.Join(t.TempDir(), "authority.sqlite")
	store, err := projectrecords.OpenPolicyStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.InitializeCurrentPolicies(ctx, []projectrecords.CurrentAttemptPolicyConfig{cfg}); err != nil {
		t.Fatal(err)
	}
	admitted, stopRecords := admitEgressSource(t, ctx, store, cfg)
	defer stopRecords()
	staged := stageEgressSource(t, "package fixture\n")

	other, err := projectrecords.OpenPolicyStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := other.InitializeCurrentPolicies(ctx, []projectrecords.CurrentAttemptPolicyConfig{cfg}); err != nil {
		t.Fatal(err)
	}
	cfg.StepPermits, cfg.PolicyRevision = false, "new-current-revocation"
	if err := other.UpdateCurrentPolicy(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	writeUnixSourceReply(ctx, server, func(request context.Context, _ contracts.AuthenticatedCaller, _ json.RawMessage) (json.RawMessage, error) {
		writer := request.Value(nativeSourceWriterKey{}).(*nativeSourceWriter)
		outcome, err := admitted.PublishNative(request, staged, store, func(ctx context.Context, payload []byte) (operationgateway.SourceWriteDisposition, error) {
			err := writer.write(ctx, payload)
			return operationgateway.SourceWriteDisposition{Attempted: writer.attempted, Confirmed: writer.confirmed}, err
		})
		if err != nil {
			return nil, err
		}
		return nil, sourceRefusal(outcome)
	}, cfg.Caller, nil)
	var envelope unixReply
	if err := json.NewDecoder(client).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Payload) != 0 || envelope.Error != "stale pass" {
		t.Fatalf("policy denial released data or lost its reason: %+v", envelope)
	}
	proof := admitted.Evidence()
	if proof.AdmittedRevision != "admitted" || proof.CurrentRevision != cfg.PolicyRevision || proof.Write.Attempted {
		t.Fatalf("stale admission lost current policy or reached the native writer: %+v", proof)
	}
}

func admitEgressSource(t *testing.T, parent context.Context, store *projectrecords.PolicyStore, cfg projectrecords.CurrentAttemptPolicyConfig) (*operationgateway.SourcePublication, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(parent)
	connections := NewConnections()
	ready, done := make(chan struct{}), make(chan error, 1)
	go func() { done <- store.RunWithReadiness(ctx, connections.SysengBrokerProjectRecordsAccess, ready) }()
	if err := waitForProjectRecords(ctx, cancel, ready, done); err != nil {
		t.Fatal(err)
	}
	owner := &operationgateway.OperationGateway{
		Records: connections.SysengBrokerGatewayRecords, BindAgentCall: bindNativeSourceCall,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}
	call := contracts.GenerateSource{Model: contracts.ModelSelection{ModelEntry: "model/client.sysml", SnapshotKey: "and"}, TargetLanguage: "Go"}
	_, fingerprint, err := bindNativeSourceCall(call)
	if err != nil {
		t.Fatal(err)
	}
	attempt := contracts.AgentAttempt{
		Caller: cfg.Caller, AttemptId: "native-id", ProfileId: "native-profile", Operation: nativeGoSourceTool,
		ActualRoute: nativeGoSourceTool, RequestFingerprint: &fingerprint,
	}
	dispatch := contracts.AgentDispatch{Attempt: attempt, Request: call}
	invocation := "separate-invocation"
	admitted, report, err := owner.AdmitSourcePublication(ctx, attempt, dispatch, invocation)
	if err != nil || admitted == nil || report.Decision != "passed" {
		t.Fatalf("actual policy did not admit the source attempt: %+v, %v", report, err)
	}
	return admitted, func() { cancel(); <-done }
}

func stageEgressSource(t *testing.T, contents string) *brokercontracts.StagedWorkflowResult {
	t.Helper()
	reply := contracts.SourceGenerationReply{Files: []brokercontracts.SourceFile{{Path: "Fixture.go", Contents: contents}}}
	proposal, _, err := sourcepublication.ForReply("separate-invocation", reply)
	if err != nil {
		t.Fatal(err)
	}
	return &brokercontracts.StagedWorkflowResult{Reply: reply, Effects: []brokercontracts.StagedEffect{proposal}}
}
