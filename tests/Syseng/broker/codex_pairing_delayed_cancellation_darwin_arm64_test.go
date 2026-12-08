//go:build darwin && arm64

package broker_test

import (
	"context"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type delayedPairCancellation struct {
	context.Context
	registered chan struct{}
	canceled   chan struct{}
	release    <-chan struct{}
}

func (ctx delayedPairCancellation) Value(any) any { return nil }

func (ctx delayedPairCancellation) AfterFunc(cancel func()) func() bool {
	close(ctx.registered)
	return context.AfterFunc(ctx.Context, func() {
		close(ctx.canceled)
		<-ctx.release
		cancel()
	})
}

func TestCodexRequestsWiringChecksCanceledDispatchBeforeReadingPolicy(t *testing.T) {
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
	writeNativeDispatch(t, wire, nativeDispatchPayload("39", pairTool, nativeSourceCall))
	awaitCodexPairRegistration(t, registered)
	if err := wire.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("native disconnect did not cancel its request context")
	}

	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(routes.Observe)})
	late := observer.startPeer(t, true, nativePairEvent(pairSession, "39", pairTool, pairTool, "fp:snapshot-a"))
	result := late.reply(t)
	if result.Error == "" || len(result.Payload) != 0 || len(gate.reads) != 0 || len(gate.started) != 0 {
		t.Fatalf("a canceled dispatch reached the Gateway before its cancellation callback ran: %+v", result)
	}
}
