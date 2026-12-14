//go:build darwin && arm64

package broker_test

import (
	"context"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type nativePairRegistrationWatch struct {
	context.Context
	done       <-chan struct{}
	registered chan struct{}
}

func (ctx nativePairRegistrationWatch) Done() <-chan struct{} { return ctx.done }

func (ctx nativePairRegistrationWatch) AfterFunc(callback func()) func() bool {
	close(ctx.registered)
	return context.AfterFunc(ctx.Context, callback)
}

func watchNativePairRegistration(ctx context.Context, registered chan struct{}) (context.Context, func()) {
	done, cancel := context.WithCancel(context.Background())
	detach := context.AfterFunc(ctx, cancel)
	return nativePairRegistrationWatch{Context: ctx, done: done.Done(), registered: registered}, func() {
		detach()
		cancel()
	}
}

func TestCodexAttemptsWiringHandlesBothEnrollmentOrders(t *testing.T) {
	for _, name := range []string{"observation first", "dispatch first"} {
		t.Run(name, func(t *testing.T) {
			gate := newNativePairGateFixture(t)
			routes, err := broker.NewCodexAttemptRoutes(t.Context(),
				broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
				&gate.owner, gate.controlledReply)
			if err != nil {
				t.Fatal(err)
			}

			observerRegistered := make(chan struct{})
			observer := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: broker.NewCodexObservationHandler(
				func(ctx context.Context, port contracts.HostObservationPort) error {
					watched, finish := watchNativePairRegistration(ctx, observerRegistered)
					defer finish()
					return routes.Observe(watched, port)
				},
			)})
			dispatchRegistered := make(chan struct{})
			dispatch := newNativePairDispatchSocket(t, func(ctx context.Context, port contracts.AgentDispatchPort) error {
				watched, finish := watchNativePairRegistration(ctx, dispatchRegistered)
				defer finish()
				return routes.Dispatch(watched, port)
			})

			const id = "21"
			claim := nativePairEvent(pairSession, id, pairTool, pairTool, "fp:snapshot-a")
			connection := dialNativeDispatch(t, dispatch)
			var obs *codexObservationPeer
			if name == "observation first" {
				obs = observer.startPeer(t, true, claim)
				awaitCodexPairRegistration(t, observerRegistered)
				if len(gate.reads) != 0 {
					t.Fatal("observation by itself read policy")
				}
				writeNativeDispatch(t, connection, nativeDispatchPayload(id, pairTool, nativeSourceCall))
				awaitCodexPairRegistration(t, dispatchRegistered)
			} else {
				writeNativeDispatch(t, connection, nativeDispatchPayload(id, pairTool, nativeSourceCall))
				awaitCodexPairRegistration(t, dispatchRegistered)
				if len(gate.reads) != 0 {
					t.Fatal("dispatch by itself read policy")
				}
				obs = observer.startPeer(t, true, claim)
				awaitCodexPairRegistration(t, observerRegistered)
			}
			if decision := readNativePairDecision(t, obs, nativePairAttemptID(pairSession, id)); decision != "passed" {
				t.Fatalf("pair in selected registration order failed: %q", decision)
			}
			checkNativePairedReply(t, readNativeDispatch(t, connection), "snapshot-a.go")
			waitPairSignal(t, gate.reads, nativePairAttemptID(pairSession, id))
		})
	}
}

func awaitCodexPairRegistration(t *testing.T, registered <-chan struct{}) {
	t.Helper()
	select {
	case <-registered:
	case <-time.After(3 * time.Second):
		t.Fatal("the first native peer was never recorded")
	}
}
