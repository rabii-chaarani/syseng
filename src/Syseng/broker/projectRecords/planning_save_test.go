package projectRecords

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
	_ "modernc.org/sqlite"
)

func TestPlanningSavePersistsFenceReceiptAndExactRead(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)

	checkpointReceipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint)
	if err != nil || checkpointReceipt == nil || !checkpointReceipt.Committed ||
		checkpointReceipt.PlanningCheckpointIdentity == nil || *checkpointReceipt.PlanningCheckpointIdentity != checkpoint.CheckpointIdentity {
		t.Fatalf("checkpoint receipt = %+v, blocker = %s, err = %v", checkpointReceipt, receiptBlocker(checkpointReceipt), err)
	}
	if err := commitPlanning(ctx, db, caller, open); err == nil {
		t.Fatal("legacy update crossed an active save fence")
	}
	receipt, err := commitPlanningSave(ctx, db, caller, completed, exchange)
	if err != nil || receipt == nil || !receipt.Committed || receipt.PlanningResult == nil ||
		receipt.PlanningResult.Disposition != brokercontracts.PlanningStoreDispositionCommitted {
		t.Fatalf("save receipt = %+v, err = %v", receipt, err)
	}

	previousIdentity := checkpoint.CheckpointIdentity
	queued := []brokercontracts.TrustedPlanningRetryRequest{{
		InvocationId: "queued-invocation", RequestIdentity: open.RequestId,
		AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true,
	}}
	queuedCheckpoint := *checkpoint
	queuedCheckpoint.PreviousCheckpointIdentity = &previousIdentity
	queuedCheckpoint.Queued = queued
	queuedCheckpoint.QueuedDispatches = []brokercontracts.RecordedQueuedPlanningDispatch{{
		InvocationId: "queued-invocation", Caller: caller,
		Request: sysengcontracts.ContinuePlanning{RequestId: open.RequestId},
	}}
	queuedCheckpoint.OwnerContextBase64 = encodePlanningSaveContext(t, queued)
	queuedCheckpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(queuedCheckpoint)
	if err != nil {
		t.Fatal(err)
	}
	queuedReceipt, err := commitPlanningCheckpoint(ctx, db, caller, &queuedCheckpoint)
	if err != nil || queuedReceipt == nil || !queuedReceipt.Committed {
		t.Fatalf("post-receipt checkpoint receipt = %+v, err = %v", queuedReceipt, err)
	}
	checkpoint = &queuedCheckpoint
	acceptedIdentity, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, *completed)
	if err != nil {
		t.Fatal(err)
	}
	publication := &brokercontracts.PlanningReplyPublicationEvidence{
		Saved: *exchange, StoreReceiptId: receipt.PlanningResult.ReceiptId,
		AcceptedStateIdentity: acceptedIdentity, DeliveredToAdmittedCaller: true,
		DeliveredRequestId: exchange.PlanningRequestId, DeliveredPlan: completed.Plan,
	}
	publicationAck, err := commitUpdate(ctx, db, &brokercontracts.ProjectRecordUpdate{Caller: caller, PlanningPublication: publication})
	publicationIdentity, proofErr := brokercontracts.VerifiedPlanningPublication(*exchange, receipt, completed, publication)
	if err != nil || proofErr != nil || publicationAck == nil || !publicationAck.Committed ||
		publicationAck.PlanningPublicationIdentity == nil || *publicationAck.PlanningPublicationIdentity != publicationIdentity {
		t.Fatalf("publication receipt = %+v, err = %v, proof err = %v", publicationAck, err, proofErr)
	}

	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "read-invocation", RequestId: "reconcile"},
		Original: *exchange,
	}
	result, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: caller, PlanningSaveRead: &query})
	if err != nil || result == nil || result.PlanningSaveRead == nil || result.Planning == nil {
		t.Fatalf("save read = %+v, err = %v", result, err)
	}
	read := result.PlanningSaveRead
	if read.Query != query || read.OriginalReceipt == nil || read.CurrentCheckpoint == nil {
		t.Fatalf("save read = %+v, want exact query and current state", read)
	}
	if got := read.OriginalReceipt.PlanningResult; got == nil || got.ReceiptId != receipt.PlanningResult.ReceiptId ||
		!brokercontracts.SamePlanningSaveExchange(got.Saved, *exchange) {
		t.Fatalf("reconciled receipt = %+v, want %s for original exchange", got, receipt.PlanningResult.ReceiptId)
	}
	if !result.Planning.Closed || !reflect.DeepEqual(*result.Planning, *completed) {
		t.Fatalf("same-read planning record = %+v, want %+v", result.Planning, completed)
	}
	if read.RetainedPublication == nil || !reflect.DeepEqual(*read.RetainedPublication, *publication) {
		t.Fatalf("same-read retained publication = %+v, want %+v", read.RetainedPublication, publication)
	}
	application := committedPlanningApplication(t, caller, *exchange, checkpoint, receipt, completed, queued)
	ack, err := commitPlanningApplication(ctx, db, caller, completed, application)
	if err != nil || ack == nil || !ack.Committed || ack.PlanningCheckpointIdentity == nil ||
		*ack.PlanningCheckpointIdentity != checkpoint.CheckpointIdentity {
		t.Fatalf("application receipt = %+v, err = %v", ack, err)
	}
	refusedAppend := *checkpoint
	refusedAppend.PreviousCheckpointIdentity = &checkpoint.CheckpointIdentity
	refusedAppend.Queued = append(append([]brokercontracts.TrustedPlanningRetryRequest{}, queued...),
		brokercontracts.TrustedPlanningRetryRequest{InvocationId: "late-invocation", RequestIdentity: open.RequestId,
			AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true})
	refusedAppend.QueuedDispatches = append(append([]brokercontracts.RecordedQueuedPlanningDispatch{}, checkpoint.QueuedDispatches...),
		brokercontracts.RecordedQueuedPlanningDispatch{InvocationId: "late-invocation", Caller: caller,
			Request: sysengcontracts.ContinuePlanning{RequestId: open.RequestId}})
	refusedAppend.OwnerContextBase64 = encodePlanningSaveContext(t, refusedAppend.Queued)
	refusedAppend.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(refusedAppend)
	if err != nil {
		t.Fatal(err)
	}
	if late, err := commitPlanningCheckpoint(ctx, db, caller, &refusedAppend); err != nil || late == nil || late.Committed {
		t.Fatalf("post-application queue append = %+v, err = %v, want refusal", late, err)
	}
}

func TestTypedPlanningReadIsScopedAndAvoidsLegacyReads(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, _, _, _ := planningSaveFixture(t, db)
	for _, kind := range []string{designRecord, planningRules} {
		if _, err := db.Exec(`INSERT INTO project_records
			(project_id, principal_id, role, record_type, record_key, payload) VALUES (?, '', '', ?, 'current', ?)`,
			caller.ProjectId, kind, []byte("invalid gob")); err != nil {
			t.Fatal(err)
		}
	}
	key := brokercontracts.PlanningInputReadKey{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "read-1", RequestId: "preflight"},
		Caller:   caller, PlanningRequestId: open.RequestId,
		Kind: brokercontracts.PlanningInputReadKindDurableAcceptedRequest,
	}
	result, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: caller, PlanningRead: &key})
	if err != nil || result == nil || result.Blocker != nil || !reflect.DeepEqual(result.Planning, open) || result.Design != nil ||
		len(result.ConfiguredRules) != 0 || result.PlanningRead == nil || result.PlanningRead.Read != key ||
		result.PlanningRead.Status != brokercontracts.PlanningInputReadStatusObserved ||
		result.PlanningRead.AcceptedPhase != brokercontracts.AcceptedPlanningReadPhaseAwaitingSave ||
		result.PlanningRead.EstablishedPin != nil || result.PlanningRead.PayloadIdentity == nil ||
		result.PlanningRead.AcceptedStateIdentity == nil || *result.PlanningRead.PayloadIdentity != *result.PlanningRead.AcceptedStateIdentity {
		t.Fatalf("typed durable read = %+v, err = %v", result, err)
	}
	expected, err := brokercontracts.PlanningSavePayloadIdentity(caller, nil, *open)
	if err != nil || *result.PlanningRead.PayloadIdentity != expected {
		t.Fatalf("payload identity = %v, want %s, err = %v", result.PlanningRead.PayloadIdentity, expected, err)
	}
	foreign := caller
	foreign.PrincipalId = "agent-2"
	unauthorized, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: foreign, PlanningRead: &key})
	if err != nil || unauthorized == nil || unauthorized.Blocker == nil || unauthorized.Planning != nil || unauthorized.PlanningRead != nil {
		t.Fatalf("foreign typed read = %+v, err = %v, want refusal without record", unauthorized, err)
	}

	missing := key
	missing.PlanningRequestId = "missing-request"
	missingResult, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: caller, PlanningRead: &missing})
	if err != nil || missingResult == nil || missingResult.Planning != nil || missingResult.PlanningRead == nil ||
		missingResult.PlanningRead.Status != brokercontracts.PlanningInputReadStatusVerifiedAbsent {
		t.Fatalf("missing typed read = %+v, err = %v", missingResult, err)
	}
}

func TestTypedPlanningReadKeepsUnprovedClosedRecordUnestablished(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, _, completed, exchange, checkpoint := planningSaveFixture(t, db)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", receipt, err)
	}
	if err := saveRecord(ctx, db, caller.ProjectId, caller.PrincipalId, string(caller.Role), planningRecord, completed.RequestId, completed); err != nil {
		t.Fatal(err)
	}
	key := brokercontracts.PlanningInputReadKey{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "read-2", RequestId: "preflight"},
		Caller:   caller, PlanningRequestId: exchange.PlanningRequestId,
		Kind: brokercontracts.PlanningInputReadKindDurableAcceptedRequest,
	}
	result, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: caller, PlanningRead: &key})
	if err != nil || result == nil || result.Planning == nil || !result.Planning.Closed || result.PlanningRead == nil ||
		result.PlanningRead.Status != brokercontracts.PlanningInputReadStatusObserved ||
		result.PlanningRead.PayloadIdentity == nil || result.PlanningRead.AcceptedStateIdentity != nil ||
		result.PlanningRead.AcceptedPhase != "" || result.PlanningRead.EstablishedPin != nil ||
		result.PlanningSaveRead == nil || result.PlanningSaveRead.CurrentCheckpoint == nil ||
		result.PlanningSaveRead.OriginalReceipt != nil {
		t.Fatalf("closed typed read = %+v, err = %v", result, err)
	}
	expected, err := brokercontracts.PlanningSavePayloadIdentity(caller, nil, *completed)
	if err != nil || *result.PlanningRead.PayloadIdentity != expected {
		t.Fatalf("closed payload identity = %v, want %s, err = %v", result.PlanningRead.PayloadIdentity, expected, err)
	}
}

func TestRetirePlanningSaveIsDefinitiveOnceAndDoesNotWritePlanning(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", receipt, err)
	}
	receipt, err := retirePlanningSave(ctx, db, caller, exchange)
	if err != nil || receipt == nil || receipt.Committed || receipt.PlanningResult == nil || receipt.Blocker == nil {
		t.Fatalf("retirement receipt = %+v, err = %v", receipt, err)
	}
	if disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(*exchange, receipt); err != nil || disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
		t.Fatalf("retired disposition = %q, err = %v", disposition, err)
	}
	stored, _, err := loadPlanningRecord(ctx, db, caller, open.RequestId)
	if err != nil || stored == nil || !reflect.DeepEqual(stored, open) {
		t.Fatalf("retirement changed Planning record: %+v, err = %v", stored, err)
	}
	if duplicate, err := retirePlanningSave(ctx, db, caller, exchange); err != nil || duplicate == nil || duplicate.PlanningResult != nil {
		t.Fatalf("duplicate retirement = %+v, err = %v, want ambiguous refusal", duplicate, err)
	}
	if late, err := commitPlanningSave(ctx, db, caller, completed, exchange); err != nil || late == nil || late.PlanningResult != nil {
		t.Fatalf("late original save = %+v, err = %v, want refusal without a second result", late, err)
	}
	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "retire-read", RequestId: "reconcile"},
		Original: *exchange,
	}
	result, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: caller, PlanningSaveRead: &query})
	if err != nil || result == nil || result.Planning == nil || result.Planning.Closed || result.PlanningSaveRead == nil ||
		result.PlanningSaveRead.OriginalReceipt == nil || result.PlanningSaveRead.OriginalReceipt.PlanningResult.ReceiptId != receipt.PlanningResult.ReceiptId {
		t.Fatalf("retirement read = %+v, err = %v", result, err)
	}
}

func TestMalformedPlanningDiagnosticDoesNotOccupyImmutableReceipt(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, _, _, exchange, checkpoint := planningSaveFixture(t, db)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", receipt, err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if receipt, err := persistNotCommittedTx(ctx, tx, caller, *exchange, string([]byte{0xff})); err == nil || receipt != nil {
		t.Fatalf("malformed diagnostic receipt = %+v, err = %v, want validation failure", receipt, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	stored, _, err := loadPlanningSaveReceipt(ctx, db, caller, exchange.EffectId)
	if err != nil || stored != nil {
		t.Fatalf("invalid diagnostic occupied immutable receipt: %+v, err = %v", stored, err)
	}
	retired, err := retirePlanningSave(ctx, db, caller, exchange)
	if err != nil || retired == nil || retired.PlanningResult == nil {
		t.Fatalf("authoritative retirement after invalid diagnostic = %+v, err = %v", retired, err)
	}
	if disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(*exchange, retired); err != nil || disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
		t.Fatalf("retirement disposition = %q, err = %v", disposition, err)
	}
}

func TestInvalidSQLiteDiagnosticLeavesOriginalEffectRetireable(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", receipt, err)
	}
	if _, err := db.Exec(`CREATE TRIGGER controlled_invalid_diagnostic BEFORE UPDATE ON project_records
		WHEN NEW.record_type = 'planning'
		BEGIN SELECT RAISE(ABORT, CAST(X'FF' AS TEXT)); END`); err != nil {
		t.Fatal(err)
	}
	failed, err := commitPlanningSave(ctx, db, caller, completed, exchange)
	if err == nil || failed != nil {
		t.Fatalf("SQLite invalid diagnostic result = %+v, err = %v, want unresolved failure", failed, err)
	}
	stored, _, err := loadPlanningSaveReceipt(ctx, db, caller, exchange.EffectId)
	if err != nil || stored != nil {
		t.Fatalf("invalid SQLite diagnostic occupied receipt slot: %+v, err = %v", stored, err)
	}
	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "invalid-diagnostic-read", RequestId: "reconcile"},
		Original: *exchange,
	}
	read, record, err := readPlanningSave(ctx, db, caller, query)
	if err != nil || read == nil || read.CurrentCheckpoint == nil || read.OriginalReceipt != nil || record == nil || record.Closed ||
		!reflect.DeepEqual(*record, *open) {
		t.Fatalf("read after invalid diagnostic = %+v, Planning=%+v, err=%v", read, record, err)
	}
	if _, err := db.Exec("DROP TRIGGER controlled_invalid_diagnostic"); err != nil {
		t.Fatal(err)
	}
	retired, err := retirePlanningSave(ctx, db, caller, exchange)
	if err != nil || retired == nil || retired.PlanningResult == nil {
		t.Fatalf("retirement after invalid diagnostic = %+v, err = %v", retired, err)
	}
	if disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(*exchange, retired); err != nil || disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
		t.Fatalf("retired disposition = %q, err = %v", disposition, err)
	}
}

func TestPlanningRetryReplacementConsumesOnlyAppliedQueueHead(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)
	queue := []brokercontracts.TrustedPlanningRetryRequest{
		{InvocationId: "queue-head", RequestIdentity: open.RequestId, AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true},
		{InvocationId: "queue-tail", RequestIdentity: open.RequestId, AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true},
	}
	dispatches := []brokercontracts.RecordedQueuedPlanningDispatch{
		{InvocationId: "queue-head", Caller: caller, Request: sysengcontracts.ContinuePlanning{RequestId: open.RequestId}},
		{InvocationId: "queue-tail", Caller: caller, Request: sysengcontracts.ContinuePlanning{RequestId: open.RequestId}},
	}
	checkpoint.Queued = queue
	checkpoint.QueuedDispatches = dispatches
	checkpoint.OwnerContextBase64 = encodePlanningSaveContext(t, queue)
	checkpoint.CheckpointIdentity, _ = brokercontracts.PlanningCheckpointIdentity(*checkpoint)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", receipt, err)
	}
	if _, err := db.Exec(`CREATE TRIGGER abort_queued_planning_save BEFORE UPDATE ON project_records
		WHEN OLD.record_type = 'planning' BEGIN SELECT RAISE(ABORT, 'queued save blocker'); END`); err != nil {
		t.Fatal(err)
	}
	storeReceipt, err := commitPlanningSave(ctx, db, caller, completed, exchange)
	if err != nil || storeReceipt == nil || storeReceipt.PlanningResult == nil ||
		storeReceipt.PlanningResult.Disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
		t.Fatalf("store receipt = %+v, err = %v", storeReceipt, err)
	}
	acceptedIdentity, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, *open)
	if err != nil {
		t.Fatal(err)
	}
	application := &brokercontracts.PlanningSaveApplicationReceipt{
		Original: *exchange, StoreReceiptId: storeReceipt.PlanningResult.ReceiptId,
		CheckpointIdentity: checkpoint.CheckpointIdentity, AcceptedStateIdentity: acceptedIdentity,
		PendingRetries: queue, RefusedRetries: []brokercontracts.TrustedQueuedPlanningRefusal{},
	}
	application.QueueDispositionIdentity, err = brokercontracts.PlanningQueueDispositionIdentity(*application)
	if err != nil {
		t.Fatal(err)
	}
	if receipt, err := commitPlanningApplication(ctx, db, caller, nil, application); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("application receipt = %+v, err = %v", receipt, err)
	}

	remainder := queue[1:]
	dispatchRemainder := dispatches[1:]
	for _, effectID := range []string{"queue-tail", "substitute-effect"} {
		original := *exchange
		original.EffectId = effectID
		original.Exchange.InvocationId = effectID
		candidate := replacementPlanningCheckpoint(t, checkpoint, original, remainder, dispatchRemainder)
		if receipt, err := commitPlanningCheckpoint(ctx, db, caller, candidate); err != nil || receipt == nil || receipt.Committed {
			t.Fatalf("replacement that skipped/substituted the queue head committed: %+v, err = %v", receipt, err)
		}
	}
	duplicate := *exchange
	duplicate.EffectId = "queue-head"
	duplicate.Exchange.InvocationId = duplicate.EffectId
	duplicateCheckpoint := replacementPlanningCheckpoint(t, checkpoint, duplicate, queue, dispatches)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, duplicateCheckpoint); err != nil || receipt == nil || receipt.Committed {
		t.Fatalf("replacement that retained the admitted head committed: %+v, err = %v", receipt, err)
	}

	head := *exchange
	head.EffectId = "queue-head"
	head.Exchange.InvocationId = head.EffectId
	accepted := replacementPlanningCheckpoint(t, checkpoint, head, remainder, dispatchRemainder)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, accepted); err != nil || receipt == nil || !receipt.Committed ||
		receipt.PlanningCheckpointIdentity == nil || *receipt.PlanningCheckpointIdentity != accepted.CheckpointIdentity {
		t.Fatalf("oldest queued continuation replacement = %+v, err = %v", receipt, err)
	}
}

func TestPlanningRetryReplacementAcceptsNilEmptyRemainder(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)
	queue := []brokercontracts.TrustedPlanningRetryRequest{{
		InvocationId: "only-queued-call", RequestIdentity: open.RequestId,
		AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true,
	}}
	dispatches := []brokercontracts.RecordedQueuedPlanningDispatch{{
		InvocationId: "only-queued-call", Caller: caller,
		Request: sysengcontracts.ContinuePlanning{RequestId: open.RequestId},
	}}
	checkpoint.Queued = queue
	checkpoint.QueuedDispatches = dispatches
	checkpoint.OwnerContextBase64 = encodePlanningSaveContext(t, queue)
	checkpoint.CheckpointIdentity, _ = brokercontracts.PlanningCheckpointIdentity(*checkpoint)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", receipt, err)
	}
	if _, err := db.Exec(`CREATE TRIGGER abort_single_queue_save BEFORE UPDATE ON project_records
		WHEN OLD.record_type = 'planning' BEGIN SELECT RAISE(ABORT, 'single queue save blocker'); END`); err != nil {
		t.Fatal(err)
	}
	storeReceipt, err := commitPlanningSave(ctx, db, caller, completed, exchange)
	if err != nil || storeReceipt == nil || storeReceipt.PlanningResult == nil ||
		storeReceipt.PlanningResult.Disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
		t.Fatalf("store receipt = %+v, err = %v", storeReceipt, err)
	}
	application := &brokercontracts.PlanningSaveApplicationReceipt{
		Original: *exchange, StoreReceiptId: storeReceipt.PlanningResult.ReceiptId,
		CheckpointIdentity: checkpoint.CheckpointIdentity,
		PendingRetries:     queue, RefusedRetries: []brokercontracts.TrustedQueuedPlanningRefusal{},
	}
	application.AcceptedStateIdentity, err = brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, *open)
	if err != nil {
		t.Fatal(err)
	}
	application.QueueDispositionIdentity, err = brokercontracts.PlanningQueueDispositionIdentity(*application)
	if err != nil {
		t.Fatal(err)
	}
	if receipt, err := commitPlanningApplication(ctx, db, caller, nil, application); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("application receipt = %+v, err = %v", receipt, err)
	}

	retry := *exchange
	retry.EffectId = queue[0].InvocationId
	retry.Exchange.InvocationId = queue[0].InvocationId
	checkpoint = replacementPlanningCheckpoint(t, checkpoint, retry, nil, nil)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("single queued head replacement = %+v, err = %v", receipt, err)
	}
}

func replacementPlanningCheckpoint(t *testing.T, previous *brokercontracts.PlanningSaveCheckpoint, original brokercontracts.PlanningSaveExchange, queued []brokercontracts.TrustedPlanningRetryRequest, dispatches []brokercontracts.RecordedQueuedPlanningDispatch) *brokercontracts.PlanningSaveCheckpoint {
	t.Helper()
	checkpoint := *previous
	checkpoint.Original = original
	checkpoint.PreviousCheckpointIdentity = nil
	checkpoint.Queued = append([]brokercontracts.TrustedPlanningRetryRequest(nil), queued...)
	checkpoint.QueuedDispatches = append([]brokercontracts.RecordedQueuedPlanningDispatch(nil), dispatches...)
	checkpoint.OwnerContextBase64 = encodePlanningSaveContext(t, checkpoint.Queued)
	var err error
	checkpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	return &checkpoint
}

func TestPlanningSaveReconcilesAbortAndAllowsAppliedRetry(t *testing.T) {
	ctx := context.Background()
	db := newPlanningSaveTestDB(t)
	caller, open, completed, exchange, checkpoint := planningSaveFixture(t, db)
	if receipt, err := commitPlanningCheckpoint(ctx, db, caller, checkpoint); err != nil || receipt == nil || !receipt.Committed {
		t.Fatalf("checkpoint receipt = %+v, blocker = %s, err = %v", receipt, receiptBlocker(receipt), err)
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
	preflightKey := brokercontracts.PlanningInputReadKey{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "preflight-after-application", RequestId: "preflight"},
		Caller:   caller, PlanningRequestId: exchange.PlanningRequestId,
		Kind: brokercontracts.PlanningInputReadKindDurableAcceptedRequest,
	}
	preflight, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: caller, PlanningRead: &preflightKey})
	if err != nil || preflight == nil || preflight.PlanningRead == nil ||
		preflight.PlanningRead.AcceptedPhase != brokercontracts.AcceptedPlanningReadPhaseAwaitingSave ||
		preflight.PlanningRead.AcceptedStateIdentity == nil || *preflight.PlanningRead.AcceptedStateIdentity != openIdentity ||
		preflight.PlanningRead.EstablishedPin == nil || *preflight.PlanningRead.EstablishedPin != *exchange.PinnedRevisionKey {
		t.Fatalf("applied noncommit typed read = %+v, err = %v", preflight, err)
	}

	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "read-invocation", RequestId: "reconcile"},
		Original: *exchange,
	}
	read, _, err := readPlanningSave(ctx, db, caller, query)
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
	pin := "immutable-revision-pin"
	payloadID, err := brokercontracts.PlanningSavePayloadIdentity(caller, &pin, completed)
	if err != nil {
		t.Fatal(err)
	}
	exchange := &brokercontracts.PlanningSaveExchange{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "effect-1", RequestId: "save"},
		Caller:   caller, EffectId: "effect-1", PlanningRequestId: open.RequestId,
		PayloadId: payloadID, PinnedRevisionKey: &pin,
	}
	checkpoint := &brokercontracts.PlanningSaveCheckpoint{
		Original: *exchange, OwnerContextBase64: encodePlanningSaveContext(t, nil),
	}
	if _, err := brokercontracts.DecodePlanningOwnerContext(checkpoint.OwnerContextBase64); err != nil {
		t.Fatal(err)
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

func receiptBlocker(receipt *brokercontracts.StoreReceipt) string {
	if receipt == nil || receipt.Blocker == nil {
		return ""
	}
	return *receipt.Blocker
}

func committedPlanningApplication(t *testing.T, caller sysengcontracts.AuthenticatedCaller, exchange brokercontracts.PlanningSaveExchange, checkpoint *brokercontracts.PlanningSaveCheckpoint, receipt *brokercontracts.StoreReceipt, record *brokercontracts.RequestEvidence, queued []brokercontracts.TrustedPlanningRetryRequest) *brokercontracts.PlanningSaveApplicationReceipt {
	t.Helper()
	accepted, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, *record)
	if err != nil {
		t.Fatal(err)
	}
	application := &brokercontracts.PlanningSaveApplicationReceipt{
		Original: exchange, StoreReceiptId: receipt.PlanningResult.ReceiptId,
		CheckpointIdentity: checkpoint.CheckpointIdentity, AcceptedStateIdentity: accepted,
		PendingRetries: []brokercontracts.TrustedPlanningRetryRequest{},
		RefusedRetries: make([]brokercontracts.TrustedQueuedPlanningRefusal, 0, len(queued)),
	}
	for _, request := range queued {
		application.RefusedRetries = append(application.RefusedRetries, brokercontracts.TrustedQueuedPlanningRefusal{
			InvocationId: request.InvocationId, RequestIdentity: request.RequestIdentity, Recipient: request.AuthenticatedCaller,
		})
	}
	application.QueueDispositionIdentity, err = brokercontracts.PlanningQueueDispositionIdentity(*application)
	if err != nil {
		t.Fatal(err)
	}
	return application
}

func encodePlanningSaveContext(t *testing.T, queue []brokercontracts.TrustedPlanningRetryRequest) string {
	t.Helper()
	queued := make(modelvalue.Sequence, 0, len(queue))
	for _, request := range queue {
		queued = append(queued, modelvalue.Record{
			Type: "SysengUC02TrustedRetryQueue::TrustedPlanningRetryRequest",
			Fields: modelvalue.Slots{
				"invocationId": request.InvocationId, "requestIdentity": request.RequestIdentity,
				"authenticatedCaller": request.AuthenticatedCaller, "boundToOwner": request.BoundToOwner,
			},
		})
	}
	envelope := struct {
		Version string            `json:"version"`
		Context modelvalue.Record `json:"context"`
	}{
		Version: "syseng-planning-save-context-v1",
		Context: modelvalue.Record{
			Type: "SysengUC02TrustedSaveRecovery::RecordedPlanningSaveContext",
			Fields: modelvalue.Slots{
				"queued": queued,
			},
		},
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(encoded)
}
