//go:build darwin && arm64

package broker_test

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type reviewRouteLookupFunc func(context.Context, contracts.AuthenticatedCaller, contracts.ReviewCommand) (bool, error)

type reviewRouteIdentity struct {
	caller contracts.AuthenticatedCaller
	err    error
}

func (f reviewRouteLookupFunc) FinalReviewRoute(ctx context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (bool, error) {
	return f(ctx, caller, command)
}

func TestGovernedReviewRouteStartupUsesOneOptInAndNoErrorFallback(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		name := "disabled"
		if enabled {
			name = "enabled"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
			if !enabled {
				if err := os.Unsetenv("SYSENG_ENABLE_ENGINEER_REVIEW"); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			identities := make(chan reviewRouteIdentity, 1)
			engineer := contracts.AuthenticatedCaller{PrincipalId: "route-engineer", ProjectId: "route-project", Role: contracts.CallerRoleEngineer}
			var routeCalls, ordinaryCalls, finalCalls atomic.Int32
			route := reviewRouteLookupFunc(func(_ context.Context, _ contracts.AuthenticatedCaller, command contracts.ReviewCommand) (bool, error) {
				routeCalls.Add(1)
				if read, ok := command.(contracts.ReadReviewOffer); ok {
					if read.StageName == "route-error" {
						return false, errors.New("route lookup failed")
					}
					return read.StageName == "Final validation", nil
				}
				if decision, ok := command.(contracts.DecideReviewOffer); ok {
					return decision.OfferId == "reserved-final", nil
				}
				return false, nil
			})
			ordinary := func(context.Context, contracts.AuthenticatedCaller, contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
				ordinaryCalls.Add(1)
				return contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeAccepted, Reason: "ordinary route"}, nil
			}
			final := func(context.Context, contracts.AuthenticatedCaller, contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
				finalCalls.Add(1)
				return contracts.ReviewReceipt{}, errors.New("final handler failed")
			}
			dir, err := os.MkdirTemp("/tmp", "sx-review-route-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.RemoveAll(dir) })
			socket := filepath.Join(dir, "review.sock")
			serverCtx, stop := context.WithCancel(ctx)
			done := make(chan error, 1)
			go func() {
				done <- broker.ServeGovernedReviewUnixWithRoute(serverCtx, socket,
					func(_ context.Context, _ *net.UnixConn) (contracts.AuthenticatedCaller, error) {
						identity := <-identities
						return identity.caller, identity.err
					}, &gateway.OperationGateway{}, route, ordinary, final)
			}()
			waitForReviewRouteSocket(t, ctx, socket)
			t.Cleanup(func() {
				stop()
				select {
				case err := <-done:
					if err != nil && !errors.Is(err, context.Canceled) {
						t.Errorf("routed review shutdown: %v", err)
					}
				case <-time.After(time.Second):
					t.Error("routed review server did not stop")
				}
				if _, err := os.Lstat(socket); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("review socket remains: %v", err)
				}
			})

			identities <- reviewRouteIdentity{caller: engineer}
			ordinaryReceipt, ordinaryErr := broker.RequestUnixEngineerReview(ctx, socket, contracts.ReadReviewOffer{StageName: "Needs"})
			if !enabled {
				if ordinaryErr == nil || ordinaryCalls.Load() != 0 || finalCalls.Load() != 0 {
					t.Fatalf("disabled route reached a handler: ordinary=%d final=%d err=%v", ordinaryCalls.Load(), finalCalls.Load(), ordinaryErr)
				}
				return
			}
			if ordinaryErr != nil || ordinaryReceipt.Reason != "ordinary route" || ordinaryCalls.Load() != 1 {
				t.Fatalf("ordinary stage route = %+v, %v; calls=%d", ordinaryReceipt, ordinaryErr, ordinaryCalls.Load())
			}
			identities <- reviewRouteIdentity{caller: engineer}
			_, finalErr := broker.RequestUnixEngineerReview(ctx, socket, contracts.ReadReviewOffer{StageName: "Final validation"})
			if finalErr == nil || !strings.Contains(finalErr.Error(), "channel did not return a valid reply") || finalCalls.Load() != 1 || ordinaryCalls.Load() != 1 {
				t.Fatalf("final route fell back after error: calls=(%d,%d) err=%v", ordinaryCalls.Load(), finalCalls.Load(), finalErr)
			}
			priorRouteCalls := routeCalls.Load()
			identities <- reviewRouteIdentity{caller: engineer}
			_, routeErr := broker.RequestUnixEngineerReview(ctx, socket, contracts.ReadReviewOffer{StageName: "route-error"})
			if routeErr == nil || !strings.Contains(routeErr.Error(), "channel did not return a valid reply") || routeCalls.Load() != priorRouteCalls+1 || ordinaryCalls.Load() != 1 || finalCalls.Load() != 1 {
				t.Fatalf("route lookup failure reached a handler: calls=(%d,%d) err=%v", ordinaryCalls.Load(), finalCalls.Load(), routeErr)
			}
		})
	}
}

func waitForReviewRouteSocket(t *testing.T, ctx context.Context, socket string) {
	t.Helper()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if info, err := os.Lstat(socket); err == nil && info.Mode()&os.ModeSocket != 0 {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("review route socket did not start: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}
