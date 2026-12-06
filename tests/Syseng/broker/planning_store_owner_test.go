package broker_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
)

func TestGovernedPlanningStoreHasOneLiveOwner(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "records.sqlite")
	ready := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
			if !edge.SolePlanningOwner {
				return errors.New("first broker failed to establish sole Planning ownership")
			}
			close(ready)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("first broker failed to start: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	second := broker.WithGovernedRecords(ctx, path, func(context.Context, *gateway.OperationGateway) error {
		return errors.New("a second Planning owner entered the same store")
	})
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if second == nil || !strings.Contains(second.Error(), "reserve the local Planning owner") {
		t.Fatalf("concurrent broker did not fail with ownership contention: %v", second)
	}
	if err := broker.WithGovernedRecords(ctx, path, func(_ context.Context, edge *gateway.OperationGateway) error {
		if !edge.SolePlanningOwner {
			return errors.New("later broker could not acquire the released owner reservation")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
