//go:build darwin && arm64

package broker_test

import (
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
)

func TestCodexAttemptsWiringKeepsOriginalObservationAndSettlesIndependently(t *testing.T) {
	gate := newNativePairGateFixture(t)
	scope := broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession}
	routes, err := broker.NewCodexAttemptRoutes(t.Context(), scope, &gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}
	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(routes.Observe)})
	dispatch := newNativePairDispatchSocket(t, routes.Dispatch)
	observeID := nativePairAttemptID(pairSession, "7")
	event := nativePairEvent(pairSession, "7", pairTool, pairTool, "fp:hold-report")
	original := observer.startPeer(t, true, event)
	connection := dialNativeDispatch(t, dispatch)
	writeNativeDispatch(t, connection, nativeDispatchPayload("7", pairTool, strings.Replace(nativeSourceCall, "snapshot-a", "hold-report", 1)))
	waitPairSignal(t, gate.reads, observeID)

	duplicate := observer.startPeer(t, true, event)
	if rejection := duplicate.reply(t); rejection.Error == "" || len(rejection.Payload) != 0 {
		t.Fatalf("duplicate replaced or supplemented an active observation: %+v", rejection)
	}
	close(gate.policyRelease)
	if decision := readNativePairDecision(t, original, observeID); decision != "passed" {
		t.Fatalf("the original observer did not retain its modeled pass: %q", decision)
	}
	waitPairSignal(t, gate.started, observeID)
	close(gate.replyRelease)
	checkNativePairedReply(t, readNativeDispatch(t, connection), "hold-report.go")

	retired := observer.startPeer(t, true, event)
	if rejection := retired.reply(t); rejection.Error == "" || len(rejection.Payload) != 0 {
		t.Fatalf("settled attempt was accepted again: %+v", rejection)
	}
	if len(gate.reads) != 0 {
		t.Fatal("duplicate observation or retired identity read policy")
	}
}
