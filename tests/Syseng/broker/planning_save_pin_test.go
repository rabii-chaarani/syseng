package broker_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	planningcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestGovernedPlanningRetainsAnIndependentlyEstablishedPin(t *testing.T) {
	checkGovernedPlanningReadmission(t, false)
}

func TestGovernedPlanningReadmitsTheDurableQueueHeadAfterNonCommit(t *testing.T) {
	checkGovernedPlanningReadmission(t, true)
}

func checkGovernedPlanningReadmission(t *testing.T, queued bool) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "pinned-save", CallerId: caller.PrincipalId, ModelRevision: "requested-revision",
		ScenarioSelections: []string{"PublishPlan"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "PublishPlan"}}},
	}
	pin := "immutable-revision-key"
	err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "records.sqlite"), func(ctx context.Context, edge *gateway.OperationGateway) error {
		update := func(value *brokercontracts.ProjectRecordUpdate) (*brokercontracts.StoreReceipt, error) {
			value.Caller = caller
			select {
			case edge.Records.Update <- value:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			select {
			case receipt := <-edge.Records.Commit:
				return receipt, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		seed, err := update(&brokercontracts.ProjectRecordUpdate{Planning: &record})
		if err != nil || seed == nil || !seed.Committed {
			return fmt.Errorf("seed open Planning record: %+v, %v", seed, err)
		}
		completed := record
		completed.Closed = true
		payload, err := brokercontracts.PlanningSavePayloadIdentity(caller, &pin, completed)
		if err != nil {
			return err
		}
		// Establish a previous scoped, definitively failed effect that already owns the pin.
		original := brokercontracts.PlanningSaveExchange{
			Exchange: brokercontracts.EvidenceExchange{InvocationId: "failed-effect", RequestId: "save"},
			Caller:   caller, EffectId: "failed-effect", PlanningRequestId: record.RequestId, PayloadId: payload,
			PinnedRevisionKey: &pin,
		}
		raw := `{"version":"syseng-planning-save-context-v1","context":{"Type":"SysengUC02TrustedSaveRecovery::RecordedPlanningSaveContext","Fields":{"queued":[]}}}`
		checkpoint := brokercontracts.PlanningSaveCheckpoint{Original: original, OwnerContextBase64: base64.StdEncoding.EncodeToString([]byte(raw))}
		checkpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(checkpoint)
		if err != nil {
			return err
		}
		out, err := update(&brokercontracts.ProjectRecordUpdate{PlanningCheckpoint: &checkpoint})
		if err != nil || out == nil || !out.Committed {
			return fmt.Errorf("seed independently pinned checkpoint: %+v, %v", out, err)
		}
		if queued {
			for _, id := range []string{"oldest-invocation", "next-invocation"} {
				compact := brokercontracts.TrustedPlanningRetryRequest{
					InvocationId: id, RequestIdentity: record.RequestId, AuthenticatedCaller: caller.PrincipalId, BoundToOwner: true,
				}
				previous := checkpoint.CheckpointIdentity
				checkpoint.PreviousCheckpointIdentity = &previous
				checkpoint.Queued = append(checkpoint.Queued, compact)
				checkpoint.QueuedDispatches = append(checkpoint.QueuedDispatches, brokercontracts.RecordedQueuedPlanningDispatch{
					InvocationId: id, Caller: caller, Request: contracts.ContinuePlanning{RequestId: record.RequestId},
				})
				context, err := brokercontracts.DecodePlanningOwnerContext(checkpoint.OwnerContextBase64)
				if err != nil {
					return err
				}
				context.Fields["queued"], err = modelvalue.FromGo(checkpoint.Queued)
				if err != nil {
					return err
				}
				data, err := json.Marshal(struct {
					Version string            `json:"version"`
					Context modelvalue.Record `json:"context"`
				}{"syseng-planning-save-context-v1", context})
				if err != nil {
					return err
				}
				checkpoint.OwnerContextBase64 = base64.StdEncoding.EncodeToString(data)
				checkpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(checkpoint)
				if err != nil {
					return err
				}
				ack, err := update(&brokercontracts.ProjectRecordUpdate{PlanningCheckpoint: &checkpoint})
				if err != nil || ack == nil || !ack.Committed {
					return fmt.Errorf("append authenticated dispatch %s: %+v, %v", id, ack, err)
				}
			}
		}
		out, err = update(&brokercontracts.ProjectRecordUpdate{PlanningSave: &original})
		if err != nil || out == nil || out.PlanningResult == nil || out.PlanningResult.Disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
			return fmt.Errorf("establish the original pinned non-commit: %+v, %v", out, err)
		}
		openID, err := brokercontracts.PlanningSavePayloadIdentity(caller, &pin, record)
		if err != nil {
			return err
		}
		applied := brokercontracts.PlanningSaveApplicationReceipt{
			Original: original, StoreReceiptId: out.PlanningResult.ReceiptId,
			CheckpointIdentity: checkpoint.CheckpointIdentity, AcceptedStateIdentity: openID, PendingRetries: checkpoint.Queued,
		}
		applied.QueueDispositionIdentity, err = brokercontracts.PlanningQueueDispositionIdentity(applied)
		if err != nil {
			return err
		}
		out, err = update(&brokercontracts.ProjectRecordUpdate{PlanningApplication: &applied})
		if err != nil || out == nil || !out.Committed {
			return fmt.Errorf("seed prior durable owner application: %+v, %v", out, err)
		}
		if queued {
			changed := contracts.ContinuePlanning{
				RequestId:   record.RequestId,
				Corrections: []planningcontracts.ScenarioSelectionCorrection{{UnresolvedSelection: "A", ReplacementSelection: "B"}},
			}
			if _, err := edge.ContinuePlanning(ctx, caller, changed); err == nil {
				return errors.New("a different request body displaced the original queue head")
			}
		}
		reply, err := edge.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: record.RequestId})
		if err != nil || reply.RequestId != record.RequestId || reply.Outcome != "plan" || reply.ReturnedPlan == nil ||
			len(reply.ReturnedPlan.Tasks) != 1 || reply.ReturnedPlan.Tasks[0].SourceElement != "PublishPlan" {
			return fmt.Errorf("pinned continuation changed the retained plan: %+v, %v", reply, err)
		}
		current, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
		if err != nil {
			return err
		}
		next := current.PlanningSaveRead.CurrentCheckpoint
		saved := next.Original
		if queued {
			if saved.EffectId != "oldest-invocation" || len(next.Queued) != 1 || len(next.QueuedDispatches) != 1 ||
				next.Queued[0].InvocationId != "next-invocation" || next.QueuedDispatches[0].InvocationId != "next-invocation" ||
				next.QueuedDispatches[0].Caller != caller {
				return fmt.Errorf("the save did not readmit only the original queue head: %+v", next)
			}
		}
		if saved.PinnedRevisionKey == nil || *saved.PinnedRevisionKey != pin || saved.PayloadId != payload || saved.EffectId == original.EffectId {
			return errors.New("authorized continuation substituted the immutable pin or prior effect")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
