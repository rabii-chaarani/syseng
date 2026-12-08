//go:build darwin && arm64

package broker_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCodexAttemptsWiringRequiresTheActualProtectedReportWrite(t *testing.T) {
	gate := newNativePairGateFixture(t)
	routes, err := broker.NewCodexAttemptRoutes(t.Context(),
		broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
		&gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}

	staged := make(chan struct{})
	resume := make(chan struct{})
	defer close(resume)
	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(
		func(ctx context.Context, port contracts.HostObservationPort) error {
			if err := routes.Observe(ctx, port); err != nil {
				return err
			}
			close(staged)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-resume:
				return nil
			}
		},
	)})
	path := newNativePairDispatchSocket(t, routes.Dispatch)
	wire := dialNativeDispatch(t, path)
	writeNativeDispatch(t, wire, nativeDispatchPayload("31", pairTool, nativeSourceCall))
	observing := observer.startPeer(t, true, nativePairEvent(pairSession, "31", pairTool, pairTool, "fp:snapshot-a"))
	select {
	case <-staged:
	case <-time.After(3 * time.Second):
		t.Fatal("the modeled report was never staged")
	}
	if err := observing.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = observing.cmd.Wait()
	reply := readNativeDispatch(t, wire)
	if reply.Error == "" || len(reply.Payload) != 0 || len(gate.started) != 0 {
		t.Fatalf("a buffered report with no protected native write permitted a dispatch reply: %+v", reply)
	}
}

func TestCodexRequestsWiringLeavesOtherJoinedReplyPendingDuringCancellation(t *testing.T) {
	gate := newNativePairGateFixture(t)
	close(gate.policyRelease)
	routes, err := broker.NewCodexAttemptRoutes(t.Context(),
		broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
		&gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}
	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(routes.Observe)})
	path := newNativePairDispatchSocket(t, routes.Dispatch)

	first := dialNativeDispatch(t, path)
	wire := strings.Replace(nativeSourceCall, "snapshot-a", "cancel-after-pass", 1)
	writeNativeDispatch(t, first, nativeDispatchPayload("32", pairTool, wire))
	obs := observer.startPeer(t, true, nativePairEvent(pairSession, "32", pairTool, pairTool, "fp:cancel-after-pass"))
	key := nativePairAttemptID(pairSession, "32")
	if report := readNativePairDecision(t, obs, key); report != "passed" {
		t.Fatal(report)
	}
	waitPairSignal(t, gate.started, key)

	second := dialNativeDispatch(t, path)
	wire = strings.Replace(nativeSourceCall, "snapshot-a", "hold-report", 1)
	writeNativeDispatch(t, second, nativeDispatchPayload("33", pairTool, wire))
	obs = observer.startPeer(t, true, nativePairEvent(pairSession, "33", pairTool, pairTool, "fp:hold-report"))
	key = nativePairAttemptID(pairSession, "33")
	if report := readNativePairDecision(t, obs, key); report != "passed" {
		t.Fatal(report)
	}
	waitPairSignal(t, gate.started, key)

	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-gate.replyCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("first protected invocation did not cancel")
	}
	close(gate.replyRelease)
	checkNativePairedReply(t, readNativeDispatch(t, second), "hold-report.go")
}
