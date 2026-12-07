// Package projectRecords: copy this test into src/Syseng/broker/projectRecords
// after the reviewed be90 publication contract is adopted.
package projectRecords

import (
	"context"
	"database/sql"
	"reflect"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestPlanningPublicationSealIsImmutableAndReadable(t *testing.T) {
	ctx := context.Background()
	db, caller, completed, exchange, checkpoint, receipt, publication := publicationFixture(t)
	identity, err := brokercontracts.VerifiedPlanningPublication(*exchange, receipt, completed, publication)
	if err != nil {
		t.Fatal(err)
	}
	first, err := commitUpdate(ctx, db, &brokercontracts.ProjectRecordUpdate{Caller: caller, PlanningPublication: publication})
	if err != nil || first == nil || !first.Committed || first.Blocker != nil ||
		first.PlanningPublicationIdentity == nil || *first.PlanningPublicationIdentity != identity {
		t.Fatalf("publication receipt = %+v, err = %v", first, err)
	}

	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "publication-read", RequestId: "reconcile"},
		Original: *exchange,
	}
	read, err := readRecords(ctx, db, &brokercontracts.RecordSelection{Caller: caller, PlanningSaveRead: &query})
	if err != nil || read == nil || read.PlanningSaveRead == nil || read.PlanningSaveRead.RetainedPublication == nil ||
		!reflect.DeepEqual(*read.PlanningSaveRead.RetainedPublication, *publication) {
		t.Fatalf("retained publication read = %+v, err = %v", read, err)
	}
	application := committedPlanningApplication(t, caller, *exchange, checkpoint, receipt, completed, nil)
	ack, err := commitPlanningApplication(ctx, db, caller, completed, application)
	if err != nil || ack == nil || !ack.Committed || ack.PlanningCheckpointIdentity == nil ||
		*ack.PlanningCheckpointIdentity != checkpoint.CheckpointIdentity {
		t.Fatalf("publication-backed application receipt = %+v, err = %v", ack, err)
	}
	// The canonical proof identity treats nil and established empty modeled
	// collections alike, so a byte-shape replay remains idempotent after apply.
	replay := *publication
	delivered := *publication.DeliveredPlan
	delivered.Tasks = append([]brokercontracts.ImplementationTask(nil), delivered.Tasks...)
	delivered.Tasks[0].Prerequisites = []string{}
	replay.DeliveredPlan = &delivered
	duplicate, err := commitUpdate(ctx, db, &brokercontracts.ProjectRecordUpdate{Caller: caller, PlanningPublication: &replay})
	if err != nil || duplicate == nil || !duplicate.Committed || duplicate.PlanningPublicationIdentity == nil ||
		*duplicate.PlanningPublicationIdentity != identity {
		t.Fatalf("exact duplicate publication receipt = %+v, err = %v", duplicate, err)
	}
	conflict := replay
	conflict.DeliveredRequestId = "other-request"
	changed, err := commitUpdate(ctx, db, &brokercontracts.ProjectRecordUpdate{Caller: caller, PlanningPublication: &conflict})
	if err != nil || changed == nil || changed.Committed || changed.PlanningPublicationIdentity != nil {
		t.Fatalf("conflicting duplicate publication receipt = %+v, err = %v", changed, err)
	}
}

func TestPlanningCommittedApplicationRequiresRetainedPublication(t *testing.T) {
	ctx := context.Background()
	db, caller, completed, exchange, checkpoint, receipt, _ := publicationFixture(t)
	application := committedPlanningApplication(t, caller, *exchange, checkpoint, receipt, completed, nil)
	ack, err := commitPlanningApplication(ctx, db, caller, completed, application)
	if err != nil || ack == nil || ack.Committed || ack.PlanningCheckpointIdentity != nil {
		t.Fatalf("application without publication = %+v, err = %v, want refusal", ack, err)
	}
}

func TestPlanningPublicationInsertFailureLeavesNoProofOrApplication(t *testing.T) {
	ctx := context.Background()
	db, caller, completed, exchange, checkpoint, receipt, publication := publicationFixture(t)
	if _, err := db.Exec(`CREATE TRIGGER abort_planning_publication BEFORE INSERT ON project_records
		WHEN NEW.record_type = 'planning-save-publication'
		BEGIN SELECT RAISE(ABORT, 'controlled publication insert blocker'); END`); err != nil {
		t.Fatal(err)
	}
	ack, err := commitUpdate(ctx, db, &brokercontracts.ProjectRecordUpdate{Caller: caller, PlanningPublication: publication})
	if err == nil || ack != nil {
		t.Fatalf("publication insert failure = %+v, err = %v, want an unacknowledged failure", ack, err)
	}
	stored, _, err := loadPlanningSavePublication(ctx, db, caller, exchange.EffectId)
	if err != nil || stored != nil {
		t.Fatalf("failed publication transaction left proof %+v, err = %v", stored, err)
	}
	applicationExists, err := recordExists(ctx, db, caller, planningSaveApplicationRecord, exchange.EffectId)
	if err != nil || applicationExists {
		t.Fatalf("failed publication transaction left application=%t, err = %v", applicationExists, err)
	}
	application := committedPlanningApplication(t, caller, *exchange, checkpoint, receipt, completed, nil)
	appAck, err := commitPlanningApplication(ctx, db, caller, completed, application)
	if err != nil || appAck == nil || appAck.Committed {
		t.Fatalf("application without a retained publication = %+v, err = %v, want refusal", appAck, err)
	}
}

func TestPlanningPublicationRejectsMismatchedEvidenceAndCheckpoint(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*brokercontracts.ProjectRecordUpdate, sysengcontracts.AuthenticatedCaller)
	}{
		{"scope", func(update *brokercontracts.ProjectRecordUpdate, caller sysengcontracts.AuthenticatedCaller) {
			update.Caller.ProjectId = "foreign-project"
		}},
		{"original exchange", func(update *brokercontracts.ProjectRecordUpdate, _ sysengcontracts.AuthenticatedCaller) {
			update.PlanningPublication.Saved.EffectId = "other-effect"
		}},
		{"receipt ID", func(update *brokercontracts.ProjectRecordUpdate, _ sysengcontracts.AuthenticatedCaller) {
			update.PlanningPublication.StoreReceiptId = "other-receipt"
		}},
		{"delivered request ID", func(update *brokercontracts.ProjectRecordUpdate, _ sysengcontracts.AuthenticatedCaller) {
			update.PlanningPublication.DeliveredRequestId = "other-request"
		}},
		{"ordered plan", func(update *brokercontracts.ProjectRecordUpdate, _ sysengcontracts.AuthenticatedCaller) {
			update.PlanningPublication.DeliveredPlan.Tasks[0], update.PlanningPublication.DeliveredPlan.Tasks[1] =
				update.PlanningPublication.DeliveredPlan.Tasks[1], update.PlanningPublication.DeliveredPlan.Tasks[0]
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			db, caller, _, _, _, _, publication := publicationFixture(t)
			update := &brokercontracts.ProjectRecordUpdate{Caller: caller, PlanningPublication: publication}
			test.mutate(update, caller)
			receipt, err := commitUpdate(ctx, db, update)
			if err != nil || receipt == nil || receipt.Committed || receipt.PlanningPublicationIdentity != nil {
				t.Fatalf("mismatched publication receipt = %+v, err = %v", receipt, err)
			}
		})
	}

	t.Run("current checkpoint", func(t *testing.T) {
		ctx := context.Background()
		db, caller, completed, exchange, checkpoint, receipt, publication := publicationFixture(t)
		if ack, err := commitUpdate(ctx, db, &brokercontracts.ProjectRecordUpdate{Caller: caller, PlanningPublication: publication}); err != nil || ack == nil || !ack.Committed {
			t.Fatalf("publication receipt = %+v, err = %v", ack, err)
		}
		previous := checkpoint.CheckpointIdentity
		queued := []brokercontracts.TrustedPlanningRetryRequest{{
			InvocationId: "late-retry", RequestIdentity: exchange.PlanningRequestId,
			AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true,
		}}
		next := *checkpoint
		next.PreviousCheckpointIdentity = &previous
		next.Queued = queued
		next.QueuedDispatches = []brokercontracts.RecordedQueuedPlanningDispatch{{
			InvocationId: queued[0].InvocationId, Caller: caller,
			Request: sysengcontracts.ContinuePlanning{RequestId: exchange.PlanningRequestId},
		}}
		next.OwnerContextBase64 = encodePlanningSaveContext(t, queued)
		next.CheckpointIdentity, _ = brokercontracts.PlanningCheckpointIdentity(next)
		if ack, err := commitPlanningCheckpoint(ctx, db, caller, &next); err != nil || ack == nil || !ack.Committed {
			t.Fatalf("checkpoint append = %+v, err = %v", ack, err)
		}
		application := committedPlanningApplication(t, caller, *exchange, checkpoint, receipt, completed, queued)
		ack, err := commitPlanningApplication(ctx, db, caller, completed, application)
		if err != nil || ack == nil || ack.Committed || ack.PlanningCheckpointIdentity != nil {
			t.Fatalf("stale-checkpoint application = %+v, err = %v, want refusal", ack, err)
		}
	})
}

func publicationFixture(t *testing.T) (*sql.DB, sysengcontracts.AuthenticatedCaller, *brokercontracts.RequestEvidence,
	*brokercontracts.PlanningSaveExchange, *brokercontracts.PlanningSaveCheckpoint, *brokercontracts.StoreReceipt,
	*brokercontracts.PlanningReplyPublicationEvidence) {
	t.Helper()
	db := newPlanningSaveTestDB(t)
	caller, open, _, exchange, checkpoint := planningSaveFixture(t, db)
	open.Plan = &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{
		{SourceElement: "First"}, {SourceElement: "Second"},
	}}
	completed := *open
	completed.Closed = true
	payload, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, completed)
	if err != nil {
		t.Fatal(err)
	}
	exchange.PayloadId = payload
	checkpoint.Original = *exchange
	checkpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(*checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveRecord(context.Background(), db, caller.ProjectId, caller.PrincipalId, string(caller.Role), planningRecord, open.RequestId, open); err != nil {
		t.Fatal(err)
	}
	if ack, err := commitPlanningCheckpoint(context.Background(), db, caller, checkpoint); err != nil || ack == nil || !ack.Committed {
		t.Fatalf("checkpoint receipt = %+v, err = %v", ack, err)
	}
	receipt, err := commitPlanningSave(context.Background(), db, caller, &completed, exchange)
	if err != nil || receipt == nil || !receipt.Committed || receipt.PlanningResult == nil {
		t.Fatalf("save receipt = %+v, err = %v", receipt, err)
	}
	accepted, err := brokercontracts.PlanningSavePayloadIdentity(caller, exchange.PinnedRevisionKey, completed)
	if err != nil {
		t.Fatal(err)
	}
	publication := &brokercontracts.PlanningReplyPublicationEvidence{
		Saved: *exchange, StoreReceiptId: receipt.PlanningResult.ReceiptId,
		AcceptedStateIdentity: accepted, DeliveredToAdmittedCaller: true,
		DeliveredRequestId: exchange.PlanningRequestId, DeliveredPlan: completed.Plan,
	}
	return db, caller, &completed, exchange, checkpoint, receipt, publication
}
