package projectRecords_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	projectRecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCanceledPolicyFenceRetainsWriteReservationUntilCallbackReturns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := currentPolicyConfig(caller, "policy-revision-7")
	store, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close ProjectRecords policy store: %v", err)
		}
	})
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	writer, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Errorf("close second ProjectRecords policy store: %v", err)
		}
	})
	if err := writer.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}

	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: config.Operation}
	entered, callbackCanceled, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseCallback := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseCallback)
	fenceDone := make(chan error, 1)
	fenceCtx, cancelFence := context.WithCancel(context.Background())
	defer cancelFence()
	go func() {
		found, err := store.WithCurrentPolicy(fenceCtx, attempt, func(ctx context.Context, policy brokercontracts.StoredAttemptPolicy) error {
			if policy.AttemptId != attempt.AttemptId {
				return errors.New("policy was not bound to the actual attempt ID")
			}
			close(entered)
			<-ctx.Done()
			close(callbackCanceled)
			<-release
			return ctx.Err()
		})
		if err == nil && !found {
			err = errors.New("fenced policy was not found")
		}
		fenceDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(exchangeTimeout):
		t.Fatal("policy fence did not enter callback")
	}
	cancelFence()
	select {
	case <-callbackCanceled:
	case <-time.After(exchangeTimeout):
		t.Fatal("callback did not observe invocation cancellation")
	}

	updated := config
	updated.PolicyRevision = "policy-revision-8"
	writeCtx, cancelWrite := context.WithTimeout(context.Background(), exchangeTimeout)
	defer cancelWrite()
	writeDone := make(chan error, 1)
	go func() { writeDone <- writer.UpdateCurrentPolicy(writeCtx, updated) }()
	writerReturned := false
	var writeErr error
	select {
	case writeErr = <-writeDone:
		writerReturned = true
	case <-time.After(200 * time.Millisecond):
	}
	releaseCallback()
	if err := <-fenceDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled fence returned %v, want invocation cancellation", err)
	}
	if writerReturned && writeErr == nil {
		t.Fatal("second SQLite handle committed while the canceled callback was still active")
	}
	if !writerReturned {
		select {
		case writeErr = <-writeDone:
		case <-time.After(exchangeTimeout):
			t.Fatal("second-handle writer did not finish after callback release")
		}
	}
	if writeErr != nil {
		if err := writer.UpdateCurrentPolicy(context.Background(), updated); err != nil {
			t.Fatalf("commit policy after callback release: %v (first write: %v)", err, writeErr)
		}
	}
	found, policy, err := readCurrentPolicy(t, store, attempt)
	if err != nil || !found || policy == nil || policy.PolicyRevision != updated.PolicyRevision {
		t.Fatalf("current policy after callback release = (%+v, found=%t, err=%v), want revision %s", policy, found, err, updated.PolicyRevision)
	}
}

func TestPolicyFenceAcquisitionHonorsInvocationDeadline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	config := currentPolicyConfig(caller, "policy-revision-7")
	first, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := first.Close(); err != nil {
			t.Errorf("close first ProjectRecords policy store: %v", err)
		}
	})
	if err := first.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	second, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := second.Close(); err != nil {
			t.Errorf("close second ProjectRecords policy store: %v", err)
		}
	})
	if err := second.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}

	attempt := sysengcontracts.AgentAttempt{Caller: caller, AttemptId: "2", Operation: config.Operation}
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseCallback := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseCallback)
	fenceDone := make(chan error, 1)
	go func() {
		found, err := first.WithCurrentPolicy(context.Background(), attempt, func(_ context.Context, _ brokercontracts.StoredAttemptPolicy) error {
			close(entered)
			<-release
			return nil
		})
		if err == nil && !found {
			err = errors.New("fenced policy was not found")
		}
		fenceDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(exchangeTimeout):
		t.Fatal("first policy fence did not acquire the SQLite reservation")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	callbackInvoked := false
	acquireDone := make(chan error, 1)
	go func() {
		_, err := second.WithCurrentPolicy(ctx, attempt, func(context.Context, brokercontracts.StoredAttemptPolicy) error {
			callbackInvoked = true
			return nil
		})
		acquireDone <- err
	}()
	var acquireErr error
	select {
	case acquireErr = <-acquireDone:
	case <-time.After(exchangeTimeout):
		t.Fatal("contended policy fence ignored invocation cancellation")
	}
	releaseCallback()
	if err := <-fenceDone; err != nil {
		t.Fatal(err)
	}
	if !errors.Is(acquireErr, context.DeadlineExceeded) {
		t.Fatalf("contended fence acquisition error = %v, want invocation deadline", acquireErr)
	}
	if callbackInvoked {
		t.Fatal("callback ran without acquiring the policy fence")
	}
	updated := config
	updated.PolicyRevision = "policy-revision-8"
	if err := second.UpdateCurrentPolicy(context.Background(), updated); err != nil {
		t.Fatalf("writer after canceled acquisition: %v", err)
	}
}

func TestClosedPolicyStoreDoesNotPublishReadiness(t *testing.T) {
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	store, err := projectRecords.OpenPolicyStore(context.Background(), filepath.Join(t.TempDir(), "project-records.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{currentPolicyConfig(caller, "policy-revision-7")}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	access, peer := projectRecordsPorts()
	close(peer.Selection)
	close(peer.Update)
	ready := make(chan struct{})
	if err := store.RunWithReadiness(context.Background(), access, ready); err == nil {
		t.Fatal("closed ProjectRecords policy store started")
	}
	select {
	case <-ready:
		t.Fatal("closed ProjectRecords policy store published readiness")
	default:
	}
}
