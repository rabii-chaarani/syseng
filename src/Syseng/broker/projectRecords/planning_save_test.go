package projectRecords

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	_ "modernc.org/sqlite"
)

func TestPlanningSavePersistsFenceReceiptAndExactRead(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)

	checkpointReceipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint)
	if err != nil || checkpointReceipt == nil || !checkpointReceipt.Committed ||
		checkpointReceipt.PlanningCheckpointIdentity == nil || *checkpointReceipt.PlanningCheckpointIdentity != checkpoint.CheckpointIdentity {
		t.Fatalf("checkpoint receipt = %+v, err = %v", checkpointReceipt, err)
	}
	if err := commitPlanning(ctx, db, caller, open); err == nil {
		t.Fatal("legacy update crossed an active save fence")
	}
	previousIdentity := checkpoint.CheckpointIdentity
	queuedCheckpoint := *checkpoint
	queuedCheckpoint.PreviousCheckpointIdentity = &previousIdentity
	queuedCheckpoint.Queued = []brokercontracts.TrustedPlanningRetryRequest{{
		InvocationId: "queued-invocation", RequestIdentity: open.RequestId,
		AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true,
	}}
	queuedCheckpoint.QueuedDispatches = []brokercontracts.RecordedQueuedPlanningDispatch{{
		InvocationId: "queued-invocation", Caller: caller,
		Request: sysengcontracts.ContinuePlanning{RequestId: open.RequestId},
	}}
	queuedCheckpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(queuedCheckpoint)
	if err != nil {
		t.Fatal(err)
	}
	queuedReceipt, err := commitPlanningCheckpoint(ctx, db, caller, &queuedCheckpoint)
	if err != nil || queuedReceipt == nil || !queuedReceipt.Committed {
		t.Fatalf("queued checkpoint receipt = %+v, err = %v", queuedReceipt, err)
	}
	checkpoint = &queuedCheckpoint

	receipt, err := commitPlanningSave(ctx, db, caller, completed, exchange)
	if err != nil || receipt == nil || !receipt.Committed || receipt.PlanningResult == nil ||
		receipt.PlanningResult.Disposition != brokercontracts.PlanningStoreDispositionCommitted {
		t.Fatalf("save receipt = %+v, err = %v", receipt, err)
	}

	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "read-invocation", RequestId: "reconcile"},
		Original: *exchange,
	}
	read, err := readPlanningSave(ctx, db, caller, query)
	if err != nil || read == nil || read.Query != query || read.OriginalReceipt == nil || read.CurrentCheckpoint == nil {
		t.Fatalf("save read = %+v, err = %v", read, err)
	}
	if got := read.OriginalReceipt.PlanningResult; got == nil || got.ReceiptId != receipt.PlanningResult.ReceiptId ||
		!brokercontracts.SamePlanningSaveExchange(got.Saved, *exchange) {
		t.Fatalf("reconciled receipt = %+v, want %s for original exchange", got, receipt.PlanningResult.ReceiptId)
	}
}

func TestPlanningSaveReconcilesAbortAndAllowsAppliedRetry(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", receipt, err)
	}
	if _, err := db.Exec(`CREATE TRIGGER controlled_planning_abort BEFORE UPDATE ON project_records
		WHEN OLD.record_type = 'planning'
		BEGIN SELECT RAISE(ABORT, 'controlled save blocker'); END`); err != nil {
		t.Fatal(err)
	}

	receipt, err := commitPlanningSave(ctx, db, caller, completed, exchange)
	if err != nil || receipt == nil || receipt.Committed || receipt.Blocker == nil || receipt.PlanningResult == nil {
		t.Fatalf("aborted save receipt = %+v, err = %v", receipt, err)
	}
	if !strings.Contains(*receipt.Blocker, "controlled save blocker") {
		t.Fatalf("blocker = %q, want original SQLite trigger error", *receipt.Blocker)
	}
	if disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(*exchange, receipt); err != nil || disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
		t.Fatalf("verified disposition = %q, err = %v", disposition, err)
	}

	openIdentity, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, *open)
	if err != nil {
		t.Fatal(err)
	}
	application := &brokercontracts.PlanningSaveApplicationReceipt{
		Original: *exchange, StoreReceiptId: receipt.PlanningResult.ReceiptId,
		CheckpointIdentity: checkpoint.CheckpointIdentity, AcceptedStateIdentity: openIdentity,
		PendingRetries: []brokercontracts.TrustedPlanningRetryRequest{},
		RefusedRetries: []brokercontracts.TrustedQueuedPlanningRefusal{},
	}
	application.QueueDispositionIdentity, err = brokercontracts.PlanningQueueDispositionIdentity(*application)
	if err != nil {
		t.Fatal(err)
	}
	ack, err := commitPlanningApplication(ctx, db, caller, nil, application)
	if err != nil || ack == nil || !ack.Committed || ack.PlanningCheckpointIdentity == nil || *ack.PlanningCheckpointIdentity != checkpoint.CheckpointIdentity {
		t.Fatalf("application receipt = %+v, err = %v", ack, err)
	}

	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "read-invocation", RequestId: "reconcile"},
		Original: *exchange,
	}
	read, err := readPlanningSave(ctx, db, caller, query)
	if err != nil || read == nil || read.OriginalReceipt == nil || read.OwnerApplication == nil {
		t.Fatalf("reconciled read = %+v, err = %v", read, err)
	}

	retry := *exchange
	retry.EffectId = "effect-2"
	retry.Exchange.InvocationId = retry.EffectId
	retryCheckpoint := *checkpoint
	retryCheckpoint.Original = retry
	retryCheckpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(retryCheckpoint)
	if err != nil {
		t.Fatal(err)
	}
	retryReceipt, err := commitPlanningCheckpoint(ctx, db, caller, &retryCheckpoint)
	if err != nil || retryReceipt == nil || !retryReceipt.Committed || retryReceipt.PlanningCheckpointIdentity == nil ||
		*retryReceipt.PlanningCheckpointIdentity != retryCheckpoint.CheckpointIdentity {
		t.Fatalf("replacement checkpoint receipt = %+v, err = %v", retryReceipt, err)
	}
	if hint, err := planningSaveDiscoveryHint(ctx, db, caller, retry.PlanningRequestId); err != nil || hint == nil ||
		hint.CurrentCheckpoint == nil || !brokercontracts.SamePlanningSaveExchange(hint.CurrentCheckpoint.Original, retry) ||
	hint.OriginalReceipt != nil {
		t.Fatalf("current checkpoint hint = %+v, err = %v", hint, err)
	}
}

func newPlanningSaveTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "records.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE project_records (
		project_id TEXT NOT NULL,
		principal_id TEXT NOT NULL,
		role TEXT NOT NULL,
		record_type TEXT NOT NULL,
		record_key TEXT NOT NULL,
		payload BLOB NOT NULL,
		PRIMARY KEY (project_id, principal_id, role, record_type, record_key)
	)`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func planningSaveFixture(t *testing.T, db *sql.DB) (sysengcontracts.AuthenticatedCaller, *brokercontracts.RequestEvidence, *brokercontracts.RequestEvidence, *brokercontracts.PlanningSaveExchange, *brokercontracts.PlanningSaveCheckpoint) {
	t.Helper()
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	outcome := "ready"
	plan := &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{
		SourceElement: "Build", ObservableOutcome: &outcome,
	}}}
	open := &brokercontracts.RequestEvidence{
		RequestId: "request-1", CallerId: caller.PrincipalId, ModelRevision: "revision-1",
		ScenarioSelections: []string{"Build"}, Plan: plan,
	}
	completed := *open
	completed.Closed = true
	pin := open.ModelRevision
	payloadID, err := brokercontracts.PlanningSavePayloadIdentity(caller, &pin, completed)
	if err != nil {
		t.Fatal(err)
	}
	exchange := &brokercontracts.PlanningSaveExchange{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "effect-1", RequestId: "save"},
		Caller: caller, EffectId: "effect-1", PlanningRequestId: open.RequestId,
		PayloadId: payloadID, PinnedRevisionKey: &pin,
	}
	ownerContext, err := json.Marshal(map[string]any{"version": 1, "requestId": open.RequestId})
	if err != nil {
		t.Fatal(err)
	}
	checkpoint := &brokercontracts.PlanningSaveCheckpoint{
		Original: *exchange, OwnerContextBase64: base64.StdEncoding.EncodeToString(ownerContext),
	}
	checkpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(*checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveRecord(context.Background(), db, caller.ProjectId, caller.PrincipalId, string(caller.Role), planningRecord, open.RequestId, open); err != nil {
		t.Fatal(err)
	}
	return caller, open, &completed, exchange, checkpoint
}
