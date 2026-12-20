package broker_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	planningOwner "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	_ "modernc.org/sqlite"
)

func TestWithGovernedRecordsCancellationAtReadinessDoesNotInvokeCallback(t *testing.T) {
	t.Run("already canceled before start", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		var callbacks atomic.Int32
		err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "records.sqlite"), func(context.Context, *gateway.OperationGateway) error {
			callbacks.Add(1)
			return nil
		})
		if !errors.Is(err, context.Canceled) || callbacks.Load() != 0 {
			t.Fatalf("pre-canceled call returned %v after %d callbacks", err, callbacks.Load())
		}
	})

	const attempts = 32
	var callbacksAfterCancellation atomic.Int32
	for attempt := 0; attempt < attempts; attempt++ {
		path := filepath.Join(t.TempDir(), fmt.Sprintf("records-%d.sqlite", attempt))
		initial, err := initializeRecordsFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var readyObserved atomic.Bool
		ctx, cancel, observed := newCancelOnDoneCallContext(3, func() {
			readyObserved.Store(waitForRecordsSchema(path, initial, 3*time.Second))
		})
		var callbacks atomic.Int32
		err = broker.WithGovernedRecords(ctx, path, func(context.Context, *gateway.OperationGateway) error {
			callbacks.Add(1)
			if errors.Is(ctx.Err(), context.Canceled) {
				callbacksAfterCancellation.Add(1)
			}
			return nil
		})
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("readiness-canceled call returned %v", err)
		}
		if !readyObserved.Load() || observed.doneCalls.Load() < 3 {
			t.Fatal("readiness control did not observe the ProjectRecords index")
		}
		if !hasProjectRecordsIndexes(path) {
			t.Fatal("ProjectRecords readiness index was not present after cancellation")
		}
		if callbacks.Load() != 0 {
			t.Fatalf("operation callback ran %d times after readiness cancellation", callbacks.Load())
		}
	}
	t.Logf("readiness cancellation attempts=%d callbacks after cancellation=%d", attempts, callbacksAfterCancellation.Load())
}

func TestContinuePlanningDoesNotAcceptStagedReplyAfterCancellation(t *testing.T) {
	const attempts = 64
	caller := contracts.AuthenticatedCaller{PrincipalId: "engineer-1", ProjectId: "project-1", Role: contracts.CallerRoleEngineer}
	connections := broker.NewConnections()
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	planningPort := connections.SysengBrokerPlanningWork
	planningPort.Staged = staged
	planningPort.RecordSelection, planningPort.ProjectRecords = nil, nil
	planningPort.RecordUpdate = make(chan *brokercontracts.ProjectRecordUpdate, 1)
	planningPort.CommitReceipt = make(chan *brokercontracts.StoreReceipt, 1)
	planningPort.EffectReceipt = nil
	ownerCtx, cancelOwner := context.WithCancel(context.Background())
	ownerDone := make(chan error, 1)
	ownerStopped := false
	go func() { ownerDone <- planningOwner.RunPlanningOperationOwner(ownerCtx, planningPort) }()
	t.Cleanup(func() {
		cancelOwner()
		if ownerStopped {
			return
		}
		select {
		case err := <-ownerDone:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("stop Planning owner: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("Planning owner did not stop")
		}
	})
	selection := make(chan *brokercontracts.RecordSelection, 1)
	records := make(chan *brokercontracts.ProjectRecordsResult, 1)
	operationGateway := &gateway.OperationGateway{
		Records: brokercontracts.ProjectRecordsPortPeer{Selection: selection, Records: records},
		Plans:   brokercontracts.WorkflowDispatchPortPeer{Dispatch: connections.SysengBrokerGatewayPlans.Dispatch, Staged: staged},
	}
	for attempt := 0; attempt < attempts; attempt++ {
		requestID := fmt.Sprintf("unknown-%d", attempt)
		records <- &brokercontracts.ProjectRecordsResult{ConfiguredRules: []brokercontracts.ConfiguredPlanningRule{}}
		// Buffer the real owner result so this test can cancel with Staged already ready.
		stageReady := atomic.Bool{}
		ctx, cancel, observed := newCancelOnDoneCallContext(5, func() {
			deadline := time.Now().Add(2 * time.Second)
			for len(staged) == 0 && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			stageReady.Store(len(staged) != 0)
		})
		_, err := operationGateway.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: requestID})
		calls := observed.doneCalls.Load()
		cancel()
		if calls != 5 {
			t.Fatalf("cancellation was observed on Done call %d, want staged-reply call 5", calls)
		}
		if !stageReady.Load() {
			t.Fatalf("Planning owner did not stage an unknown-ID refusal on attempt %d", attempt)
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("attempt %d returned reply after cancellation: err=%v", attempt, err)
		}
		select {
		case request := <-selection:
			if request == nil || request.RequestId == nil || *request.RequestId != requestID || request.Caller != caller {
				t.Fatalf("record selection = %+v, want caller-scoped read for %q", request, requestID)
			}
		default:
			t.Fatalf("attempt %d did not perform the scoped record read", attempt)
		}
		if len(planningPort.RecordUpdate) != 0 || len(planningPort.CommitReceipt) != 0 {
			t.Fatalf("attempt %d used a record update or commit receipt", attempt)
		}

		retryID := requestID + "-retry"
		records <- &brokercontracts.ProjectRecordsResult{ConfiguredRules: []brokercontracts.ConfiguredPlanningRule{}}
		retryCtx, cancelRetry := context.WithTimeout(context.Background(), 2*time.Second)
		retryReply, retryErr := operationGateway.ContinuePlanning(retryCtx, caller, contracts.ContinuePlanning{RequestId: retryID})
		cancelRetry()
		if retryErr != nil || retryReply.RequestId != retryID || retryReply.Outcome != "refused" || retryReply.ReturnedPlan != nil {
			t.Fatalf("same-gateway retry reply=%+v error=%v", retryReply, retryErr)
		}
		select {
		case request := <-selection:
			if request == nil || request.RequestId == nil || *request.RequestId != retryID || request.Caller != caller {
				t.Fatalf("retry record selection = %+v, want caller-scoped read for %q", request, retryID)
			}
		default:
			t.Fatalf("same-gateway retry did not perform a scoped record read")
		}
		if len(planningPort.RecordUpdate) != 0 || len(planningPort.CommitReceipt) != 0 {
			t.Fatalf("same-gateway retry used a record update or commit receipt")
		}
		if len(staged) != 0 {
			t.Fatalf("same-gateway retry left %d staged replies pending", len(staged))
		}
	}
	cancelOwner()
	ownerErr := <-ownerDone
	ownerStopped = true
	if ownerErr != nil && !errors.Is(ownerErr, context.Canceled) {
		t.Fatalf("Planning owner stopped unexpectedly: %v", ownerErr)
	}
	t.Logf("staged-reply cancellation attempts=%d; every attempt returned context.Canceled", attempts)
}

type cancelOnDoneCallContext struct {
	context.Context
	cancel    context.CancelFunc
	cancelAt  int32
	doneCalls atomic.Int32
	before    func()
}

func newCancelOnDoneCallContext(cancelAt int32, before func()) (context.Context, context.CancelFunc, *cancelOnDoneCallContext) {
	base, cancel := context.WithCancel(context.Background())
	ctx := &cancelOnDoneCallContext{Context: base, cancel: cancel, cancelAt: cancelAt, before: before}
	return ctx, cancel, ctx
}

func (ctx *cancelOnDoneCallContext) Done() <-chan struct{} {
	if ctx.doneCalls.Add(1) == ctx.cancelAt {
		if ctx.before != nil {
			ctx.before()
		}
		ctx.cancel()
	}
	return ctx.Context.Done()
}

func initializeRecordsFile(path string) (os.FileInfo, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := db.Close(); err != nil {
		return nil, err
	}
	return os.Stat(path)
}

func waitForRecordsSchema(path string, initial os.FileInfo, timeout time.Duration) bool {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	lastSize, lastModified := initial.Size(), initial.ModTime()
	changedAt := time.Time{}
	for {
		select {
		case <-timer.C:
			return false
		case <-ticker.C:
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			if info.Size() != lastSize || !info.ModTime().Equal(lastModified) {
				lastSize, lastModified = info.Size(), info.ModTime()
				changedAt = time.Now()
			} else if !changedAt.IsZero() && time.Since(changedAt) >= 50*time.Millisecond {
				// Avoid querying during writes. A quiet interval alone cannot
				// distinguish a stalled migration from a committed schema.
				if hasProjectRecordsIndexes(path) {
					return true
				}
				changedAt = time.Now()
			}
		}
	}
}

func hasProjectRecordsIndexes(path string) bool {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return false
	}
	defer db.Close()
	var found int64
	return db.QueryRow(`SELECT COUNT(*) FROM sqlite_master
        WHERE type = 'index' AND tbl_name = 'project_records' AND name IN (
            'project_records_planning_id',
            'project_records_planning_save_fence_id',
            'project_records_planning_save_checkpoint_id',
            'project_records_planning_save_receipt_id',
            'project_records_planning_save_application_id',
            'project_records_planning_save_publication_id'
        )`).Scan(&found) == nil && found == 6
}

func TestReadinessRejectsStablePartialSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "partial.sqlite")
	initial, err := initializeRecordsFile(path)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Simulate a stalled startup after the first index but before the
	// planning-save indexes are committed.
	if _, err := db.Exec("CREATE TABLE project_records (id INTEGER); CREATE UNIQUE INDEX project_records_planning_id ON project_records(id)"); err != nil {
		t.Fatal(err)
	}
	if waitForRecordsSchema(path, initial, 250*time.Millisecond) {
		t.Fatal("stable partial schema signalled readiness")
	}
}
