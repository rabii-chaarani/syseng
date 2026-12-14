package broker_test

import (
	"context"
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

func TestGovernedPlanningDrainsCanceledOwnerResponse(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	for _, phase := range []string{"retained record read", "checkpoint acknowledgement"} {
		t.Run(phase, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
			record := brokercontracts.RequestEvidence{
				RequestId: "cancel-save", CallerId: caller.PrincipalId, ModelRevision: "original",
				ScenarioSelections: []string{"PublishPlan"},
				Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "PublishPlan"}}},
			}
			err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "records.sqlite"), func(ctx context.Context, edge *gateway.OperationGateway) error {
				select {
				case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: caller, Planning: &record}:
				case <-ctx.Done():
					return ctx.Err()
				}
				select {
				case receipt := <-edge.Records.Commit:
					if receipt == nil || !receipt.Committed {
						return errors.New("fixture did not seed the retained request")
					}
				case <-ctx.Done():
					return ctx.Err()
				}

				intercepted, release := make(chan struct{}), make(chan struct{})
				relayCtx, stopRelay := context.WithCancel(ctx)
				defer stopRelay()
				if phase == "retained record read" {
					// The first store read is Gateway preflight. The second serves the owner.
					edge.Records.Records = delayPlanningPortResponse(relayCtx, edge.Records.Records, 2, intercepted, release)
				} else {
					edge.Records.Commit = delayPlanningPortResponse(relayCtx, edge.Records.Commit, 1, intercepted, release)
				}
				callCtx, cancelCall := context.WithCancel(ctx)
				defer cancelCall()
				canceled := make(chan error, 1)
				go func() {
					_, err := edge.ContinuePlanning(callCtx, caller, contracts.ContinuePlanning{RequestId: record.RequestId})
					canceled <- err
				}()
				select {
				case <-intercepted:
					cancelCall()
				case err := <-canceled:
					return fmt.Errorf("the call ended before the controlled %s: %v", phase, err)
				case <-ctx.Done():
					return ctx.Err()
				}
				if err := <-canceled; !errors.Is(err, context.Canceled) {
					return fmt.Errorf("the interrupted call returned %v", err)
				}
				close(release)
				reply, err := edge.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: "absent"})
				if err != nil || reply.Outcome != "refused" || reply.RequestId != "absent" || reply.ReturnedPlan != nil {
					return fmt.Errorf("the canceled owner prevented the next continuation: %+v, %v", reply, err)
				}
				if phase == "checkpoint acknowledgement" {
					before, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
					if err != nil {
						return err
					}
					retired, err := edge.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: record.RequestId})
					if err != nil || retired.Outcome != "saveBlocker" || retired.RequestId != record.RequestId ||
						retired.ReturnedPlan != nil || len(retired.Details) != 1 {
						return fmt.Errorf("the original lost write was not retired as a non-commit: %+v, %v", retired, err)
					}
					after, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
					if err != nil {
						return err
					}
					if after.Planning.Closed || before.PlanningSaveRead.CurrentCheckpoint.Original.EffectId !=
						after.PlanningSaveRead.CurrentCheckpoint.Original.EffectId {
						return errors.New("retiring the original write issued a new save")
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func delayPlanningPortResponse[T any](ctx context.Context, source <-chan T, delayAt int, intercepted chan<- struct{}, release <-chan struct{}) <-chan T {
	output := make(chan T)
	go func() {
		defer close(output)
		for index := 1; ; index++ {
			var value T
			select {
			case <-ctx.Done():
				return
			case next, open := <-source:
				if !open {
					return
				}
				value = next
			}
			if index == delayAt {
				close(intercepted)
				select {
				case <-release:
				case <-ctx.Done():
					return
				}
			}
			select {
			case output <- value:
			case <-ctx.Done():
				return
			}
		}
	}()
	return output
}
