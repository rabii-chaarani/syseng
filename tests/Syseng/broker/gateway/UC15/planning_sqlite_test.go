package verification_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLivePlanningSQLitePolicy(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	for _, revoke := range []bool{false, true} {
		t.Run(fmt.Sprint("revoke-", revoke), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			path := filepath.Join(t.TempDir(), "records.sqlite")
			store, err := records.OpenPolicyStore(ctx, path)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			request := api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Plan"}}
			op, fp, err := gateway.BindCatalogCall(request)
			if err != nil {
				t.Fatal(err)
			}
			a := agentAttempt("test", op)
			a.Operation = op
			a.RequestFingerprint = &fp
			p := storedPolicy(a, true)
			config := records.CurrentAttemptPolicyConfig{Caller: a.Caller, Operation: op, PolicyRevision: p.PolicyRevision, Workflow: p.Workflow, Step: p.Step, RequiredTool: op, RequiredStep: p.RequiredStep, StepPermits: true}
			if err := store.InitializeCurrentPolicies(ctx, []records.CurrentAttemptPolicyConfig{config}); err != nil {
				t.Fatal(err)
			}
			err = broker.WithGovernedRecords(ctx, path, func(ctx context.Context, g *gateway.OperationGateway) error {
				lifetime, stop := context.WithCancel(ctx)
				ports := broker.NewConnections()
				ready := make(chan struct{})
				done := make(chan error, 1)
				go func() { done <- store.RunWithReadiness(lifetime, ports.SysengBrokerProjectRecordsAccess, ready) }()
				select {
				case <-ready:
				case err := <-done:
					stop()
					return err
				}
				defer func() { stop(); <-done }()
				g.Records = ports.SysengBrokerGatewayRecords
				var id string
				g.PlanningRevision = func(ctx context.Context, k bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
					id = k.PlanningRequestId
					if revoke {
						config.PolicyRevision = "revoked"
						config.StepPermits = false
						if err := store.UpdateCurrentPolicy(ctx, config); err != nil {
							return nil, bc.PlanningInputReadReceipt{}, err
						}
					}
					return nil, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusVerifiedAbsent}, nil
				}
				endpoint := broker.CatalogEndpoint{Enabled: true, Profile: a.ProfileId, Records: g.Records, Policy: store, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
				host, _ := hostForAttempt(a)
				var published bool
				err := endpoint.DispatchPlanning(ctx, host, api.AgentDispatch{Attempt: a, Request: request}, g, func(_ context.Context, r api.WorkflowReply) error {
					published = r.(api.PlanningReply).Outcome == "unavailableRevision"
					return nil
				}, make(chan api.PlanningReply))
				if ctx.Err() != nil || id == "" || published == revoke || (err != nil) != revoke {
					return fmt.Errorf("protected planning blocked, id %q published %v err %v", id, published, err)
				}
				g.Records.Selection <- &bc.RecordSelection{Caller: a.Caller, RequestId: &id}
				if result := <-g.Records.Records; (result.Planning != nil) == revoke {
					return fmt.Errorf("stale write %+v", result)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
