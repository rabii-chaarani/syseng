package broker_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestGovernedPlanningRetainsAnIndependentlyEstablishedPin(t *testing.T) {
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
			CheckpointIdentity: checkpoint.CheckpointIdentity, AcceptedStateIdentity: openID,
		}
		applied.QueueDispositionIdentity, err = brokercontracts.PlanningQueueDispositionIdentity(applied)
		if err != nil {
			return err
		}
		out, err = update(&brokercontracts.ProjectRecordUpdate{PlanningApplication: &applied})
		if err != nil || out == nil || !out.Committed {
			return fmt.Errorf("seed prior durable owner application: %+v, %v", out, err)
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
		saved := current.PlanningSaveRead.CurrentCheckpoint.Original
		if saved.PinnedRevisionKey == nil || *saved.PinnedRevisionKey != pin || saved.PayloadId != payload || saved.EffectId == original.EffectId {
			return errors.New("authorized continuation substituted the immutable pin or prior effect")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
