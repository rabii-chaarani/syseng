//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const pairTool = "syseng_generate_source"
const pairSession = "paired-native-session"
const pairProfile = "paired-native-profile"

type nativePairGateFixture struct {
	owner         gateway.OperationGateway
	reads         chan string
	started       chan string
	policyRelease chan struct{}
	replyRelease  chan struct{}
	replyCanceled chan struct{}
}

func newNativePairGateFixture(t *testing.T) *nativePairGateFixture {
	t.Helper()
	selection := make(chan *brokercontracts.RecordSelection)
	records := make(chan *brokercontracts.ProjectRecordsResult)
	p := &nativePairGateFixture{
		owner: gateway.OperationGateway{Records: brokercontracts.ProjectRecordsPortPeer{Selection: selection, Records: records},
			BindAgentCall: nativeDispatchBinder, ToolAvailable: func(_ context.Context, name string) (bool, error) { return name == pairTool, nil }},
		reads: make(chan string, 12), started: make(chan string, 12), policyRelease: make(chan struct{}),
		replyRelease: make(chan struct{}), replyCanceled: make(chan struct{}, 1),
	}
	ctx := t.Context()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case request := <-selection:
				attempt := request.Attempt
				p.reads <- attempt.AttemptId
				if attempt.RequestFingerprint != nil && *attempt.RequestFingerprint == "fp:hold-report" {
					select {
					case <-ctx.Done():
						return
					case <-p.policyRelease:
					}
				}
				value := &brokercontracts.StoredAttemptPolicy{ProjectId: request.Caller.ProjectId, AttemptId: attempt.AttemptId, Operation: attempt.Operation,
					PolicyRevision: "controlled-current-r1", Workflow: "Generate", Step: "emit", RequiredStep: "emit", RequiredTool: pairTool, StepPermits: true}
				select {
				case <-ctx.Done():
					return
				case records <- &brokercontracts.ProjectRecordsResult{Policy: value}:
				}
			}
		}
	}()
	return p
}

func (p *nativePairGateFixture) controlledReply(ctx context.Context, call contracts.AgentDispatch) (contracts.WorkflowReply, error) {
	request := call.Request.(contracts.GenerateSource)
	p.started <- call.Attempt.AttemptId
	switch request.Model.SnapshotKey {
	case "hold-report":
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-p.replyRelease:
		}
	case "cancel-after-pass":
		<-ctx.Done()
		p.replyCanceled <- struct{}{}
	}
	return contracts.SourceGenerationReply{ReturnedFiles: modelvalue.List[string]{request.Model.SnapshotKey + ".go"}}, nil
}

func newNativePairDispatchSocket(t *testing.T, handler func(context.Context, contracts.AgentDispatchPort) error) string {
	t.Helper()
	dir, err := os.MkdirTemp("/private/tmp", "sxpairs-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	f := &codexObservationSocket{path: filepath.Join(dir, "s"), ctx: ctx}
	f.allowed.Store(os.Getpid(), fixtureObservedCaller())
	done := make(chan error, 1)
	go func() {
		session := broker.UnixAgentDispatchSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, Route: pairTool, SessionID: pairSession}
		done <- broker.ServeUnixAgentDispatch(ctx, f.path, f.resolveKernelPeer, session, new(nativeDispatchProbe).decode, nativeDispatchBinder, handler)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("native pair dispatch listener exit: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("native pair dispatch listener did not stop")
		}
	})
	waitForSocket(t, ctx, f.path)
	checkSocketProtection(t, dir, f.path)
	return f.path
}

func nativePairAttemptID(session, id string) string {
	raw, err := json.Marshal([2]string{session, id})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func nativePairEvent(session, id, operation, route, fingerprint string) json.RawMessage {
	data, err := json.Marshal(map[string]string{
		"attemptId": nativePairAttemptID(session, id), "profileId": pairProfile, "operation": operation,
		"actualRoute": route, "requestFingerprint": fingerprint,
	})
	if err != nil {
		panic(err)
	}
	return data
}

func waitPairSignal(t *testing.T, signal <-chan string, want string) {
	t.Helper()
	select {
	case id := <-signal:
		if id != want {
			t.Fatalf("native pair identity %q, want %q", id, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("native pair did not signal %q", want)
	}
}

func readNativePairDecision(t *testing.T, peer *codexObservationPeer, id string) string {
	t.Helper()
	reply := peer.reply(t)
	var report contracts.AttemptReport
	if reply.Error != "" || json.Unmarshal(reply.Payload, &report) != nil || report.AttemptId != id {
		t.Fatalf("expected an independent report for %s, got %s / %s", id, reply.Payload, reply.Error)
	}
	return report.Decision
}

func checkNativePairedReply(t *testing.T, response ipcReply, returnedFile string) {
	t.Helper()
	var reply contracts.SourceGenerationReply
	if response.Error != "" || json.Unmarshal(response.Payload, &reply) != nil ||
		len(reply.ReturnedFiles) != 1 || reply.ReturnedFiles[0] != returnedFile {
		t.Fatalf("wrong protected dispatch reply: %s / %s, expected %s", response.Payload, response.Error, returnedFile)
	}
}
