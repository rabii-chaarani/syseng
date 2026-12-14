//go:build darwin && arm64

package broker_test

import (
	"context"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCodexAttemptsWiringWithholdsStagedReportAfterSessionTeardown(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	gate := newNativePairGateFixture(t)
	routes, err := broker.NewCodexAttemptRoutes(ctx,
		broker.CodexAttemptSession{Caller: fixtureObservedCaller(), ProfileID: pairProfile, SessionID: pairSession},
		&gate.owner, gate.controlledReply)
	if err != nil {
		t.Fatal(err)
	}

	staged, resume := make(chan struct{}), make(chan struct{})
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
	response := make(chan error, 1)
	stillConnected := make(chan context.Context, 1)
	releaseDispatch := make(chan struct{})
	defer close(releaseDispatch)
	dispatch := newNativePairDispatchSocket(t, func(ctx context.Context, port contracts.AgentDispatchPort) error {
		err := routes.Dispatch(ctx, port)
		stillConnected <- ctx
		response <- err
		<-releaseDispatch
		return err
	})
	wire := dialNativeDispatch(t, dispatch)
	writeNativeDispatch(t, wire, nativeDispatchPayload("43", pairTool, nativeSourceCall))
	observed := observer.startPeer(t, true, nativePairEvent(pairSession, "43", pairTool, pairTool, "fp:snapshot-a"))
	select {
	case <-staged:
	case <-time.After(3 * time.Second):
		t.Fatal("observer did not stage its protected report")
	}

	cancel()
	select {
	case err := <-response:
		if err == nil {
			t.Fatal("session teardown allowed the matched call to complete")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("session teardown did not release dispatch")
	}
	if err := (<-stillConnected).Err(); err != nil {
		t.Fatalf("test must keep the native dispatch connection open after the logical session ends: %v", err)
	}
	close(resume)
	reply := observed.reply(t)
	if reply.Error == "" || len(reply.Payload) != 0 {
		t.Fatalf("session teardown left a late protected observation report eligible: %+v", reply)
	}
}
