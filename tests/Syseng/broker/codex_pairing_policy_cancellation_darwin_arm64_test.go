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

func TestCodexRequestsWiringWithholdsTheReportWhenDispatchCancelsDuringPolicyRead(t *testing.T) {
	gate := newNativePairGateFixture(t)
	routes, err := broker.NewCodexAttemptRoutes(t.Context(),
		broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
		&gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}
	registered, canceled, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	defer close(release)
	dispatch := newNativePairDispatchSocket(t, func(ctx context.Context, port contracts.AgentDispatchPort) error {
		return routes.Dispatch(delayedPairCancellation{Context: ctx, registered: registered, canceled: canceled, release: release}, port)
	})
	wire := dialNativeDispatch(t, dispatch)
	writeNativeDispatch(t, wire, nativeDispatchPayload("41", pairTool, strings.Replace(nativeSourceCall, "snapshot-a", "hold-report", 1)))
	awaitCodexPairRegistration(t, registered)

	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(routes.Observe)})
	observed := observer.startPeer(t, true, nativePairEvent(pairSession, "41", pairTool, pairTool, "fp:hold-report"))
	waitPairSignal(t, gate.reads, nativePairAttemptID(pairSession, "41"))

	if err := wire.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("native disconnect did not cancel its request context")
	}
	close(gate.policyRelease)
	result := observed.reply(t)
	if result.Error == "" || len(result.Payload) != 0 || len(gate.started) != 0 {
		t.Fatalf("Gateway returned an attempt pass after the admitted dispatch disconnected: %+v", result)
	}
}
