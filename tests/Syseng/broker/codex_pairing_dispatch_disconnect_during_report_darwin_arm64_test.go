//go:build darwin && arm64

package broker_test

import (
	"context"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCodexRequestsWiringWithholdsAStagedReportAfterDispatchDisconnect(t *testing.T) {
	gate := newNativePairGateFixture(t)
	routes, err := broker.NewCodexAttemptRoutes(t.Context(),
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
	dispatchReturned := make(chan error, 1)
	path := newNativePairDispatchSocket(t, func(ctx context.Context, port contracts.AgentDispatchPort) error {
		err := routes.Dispatch(ctx, port)
		dispatchReturned <- err
		return err
	})
	wire := dialNativeDispatch(t, path)
	writeNativeDispatch(t, wire, nativeDispatchPayload("42", pairTool, nativeSourceCall))
	observing := observer.startPeer(t, true, nativePairEvent(pairSession, "42", pairTool, pairTool, "fp:snapshot-a"))
	select {
	case <-staged:
	case <-time.After(3 * time.Second):
		t.Fatal("the observation did not stage its report")
	}
	if err := wire.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-dispatchReturned:
		if err == nil {
			t.Fatal("canceled dispatch returned successfully")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("dispatch continued after the protected connection closed")
	}
	close(resume)
	report := observing.reply(t)
	if report.Error == "" || len(report.Payload) != 0 {
		t.Fatalf("a protected report was written after the matched dispatch was canceled: %+v", report)
	}
}
