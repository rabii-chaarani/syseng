//go:build darwin && arm64

package broker_test

import (
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func TestCodexRequestsWiringRejectsUnpairedAndMismatchedAttempts(t *testing.T) {
	gate := newNativePairGateFixture(t)
	routes, err := broker.NewCodexAttemptRoutes(t.Context(),
		broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
		&gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}
	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(routes.Observe)})
	dispatch := newNativePairDispatchSocket(t, routes.Dispatch)

	wrongSession := observer.startPeer(t, true, nativePairEvent("wrong-session", "9", pairTool, pairTool, "fp:snapshot-a"))
	if denied := wrongSession.reply(t); denied.Error == "" || len(denied.Payload) != 0 {
		t.Fatalf("unpaired wrong enrolled session supplied an observation: %+v", denied)
	}
	for _, item := range []struct{ id, operation, route, fingerprint string }{
		{"10", "other-operation", pairTool, "fp:snapshot-a"},
		{"11", pairTool, "other-route", "fp:snapshot-a"},
		{"12", pairTool, pairTool, "fp:mismatched"},
	} {
		connection := dialNativeDispatch(t, dispatch)
		writeNativeDispatch(t, connection, nativeDispatchPayload(item.id, pairTool, nativeSourceCall))
		observed := observer.startPeer(t, true, nativePairEvent(pairSession, item.id, item.operation, item.route, item.fingerprint))
		report := readNativePairDecision(t, observed, nativePairAttemptID(pairSession, item.id))
		if report != "applicable approved workflow unresolved" {
			t.Fatalf("same-scope mismatch did not return the modeled unavailable-workflow result: %q", report)
		}
		refused := readNativeDispatch(t, connection)
		if refused.Error == "" || len(refused.Payload) != 0 {
			t.Fatalf("a modeled refusal supplied a workflow reply: %+v", refused)
		}
	}
	if len(gate.reads) != 0 || len(gate.started) != 0 {
		t.Fatal("an unmatched or mismatched peer advanced to policy or a reply effect")
	}
}

func TestCodexRequestsWiringCancelsOneJoinedAttemptAtItsProtectedConnection(t *testing.T) {
	gate := newNativePairGateFixture(t)
	routes, err := broker.NewCodexAttemptRoutes(t.Context(),
		broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
		&gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}
	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(routes.Observe)})
	dispatch := newNativePairDispatchSocket(t, routes.Dispatch)
	first := dialNativeDispatch(t, dispatch)
	writeNativeDispatch(t, first, nativeDispatchPayload("12", pairTool, strings.Replace(nativeSourceCall, "snapshot-a", "cancel-after-pass", 1)))
	firstObs := observer.startPeer(t, true, nativePairEvent(pairSession, "12", pairTool, pairTool, "fp:cancel-after-pass"))
	firstID := nativePairAttemptID(pairSession, "12")
	waitPairSignal(t, gate.started, firstID)
	if got := readNativePairDecision(t, firstObs, firstID); got != "passed" {
		t.Fatalf("expected controlled first pair to pass, got %q", got)
	}
	second := dialNativeDispatch(t, dispatch)
	other := observer.startPeer(t, true, nativePairEvent(pairSession, `"12"`, pairTool, pairTool, "fp:snapshot-a"))
	writeNativeDispatch(t, second, nativeDispatchPayload(`"12"`, pairTool, nativeSourceCall))
	if got := readNativePairDecision(t, other, nativePairAttemptID(pairSession, `"12"`)); got != "passed" {
		t.Fatalf("unrelated second attempt did not pass: %q", got)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-gate.replyCanceled:
	case <-time.After(3 * time.Second):
		t.Fatal("native dispatch disconnect did not cancel its joined call")
	}
	checkNativePairedReply(t, readNativeDispatch(t, second), "snapshot-a.go")
}
