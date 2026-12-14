//go:build darwin && arm64

package broker_test

import (
	"context"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type nativePairRegistrationContext struct {
	context.Context
	registered chan struct{}
}

func (ctx nativePairRegistrationContext) AfterFunc(notify func()) func() bool {
	close(ctx.registered)
	return context.AfterFunc(ctx.Context, notify)
}

func (ctx nativePairRegistrationContext) Value(any) any { return nil }

func TestCodexRequestsWiringRetiresADispatchDisconnectedBeforeJoin(t *testing.T) {
	gate := newNativePairGateFixture(t)
	routes, err := broker.NewCodexAttemptRoutes(t.Context(),
		broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
		&gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}

	registered, retired := make(chan struct{}), make(chan error, 1)
	dispatch := newNativePairDispatchSocket(t, func(ctx context.Context, port contracts.AgentDispatchPort) error {
		result := routes.Dispatch(nativePairRegistrationContext{Context: ctx, registered: registered}, port)
		retired <- result
		return result
	})
	pending := dialNativeDispatch(t, dispatch)
	writeNativeDispatch(t, pending, nativeDispatchPayload("17", pairTool, nativeSourceCall))
	select {
	case <-registered:
	case <-time.After(3 * time.Second):
		t.Fatal("protected request never reached the pending registry")
	}
	if err := pending.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-retired:
		if err == nil {
			t.Fatal("the disconnected dispatch completed without an observer")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("native disconnect did not retire the unpaired request")
	}

	observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(routes.Observe)})
	late := observer.startPeer(t, true, nativePairEvent(pairSession, "17", pairTool, pairTool, "fp:snapshot-a"))
	if result := late.reply(t); result.Error == "" || len(result.Payload) != 0 {
		t.Fatalf("late observer bound to a previously disconnected dispatch: %+v", result)
	}
	if len(gate.reads) != 0 {
		t.Fatal("an observation arrived after cancellation and still caused a policy read")
	}
}
