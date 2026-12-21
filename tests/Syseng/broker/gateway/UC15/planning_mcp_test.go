package verification_test

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func planningMCP(ctx context.Context, t *testing.T, g *gateway.OperationGateway, request api.AgentCall, allowed bool) (api.PlanningReply, error) {
	var result api.PlanningReply
	name, fp, err := gateway.BindCatalogCall(request)
	if err != nil {
		return result, err
	}
	a := agentAttempt(fmt.Sprint(time.Now().UnixNano()), name)
	a.Operation = name
	a.RequestFingerprint = &fp
	p := storedPolicy(a, true)
	p.RequiredTool = name
	lane, host, reports, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
	endpoint := broker.CatalogEndpoint{Enabled: true, Profile: a.ProfileId, Records: lane.Records, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }, Policy: scopedFence(func(ctx context.Context, _ api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
		p.StepPermits = allowed
		return true, use(ctx, p)
	})}
	receipt := make(chan api.PlanningReply, 1)
	done := make(chan error, 1)
	server, err := codexAdapter.NewCatalogServer(true, a.ProfileId, func(_ context.Context, _ any, _ string) (api.AgentAttempt, api.AgentDispatchPortPeer, error) {
		calls := make(chan api.AgentDispatch)
		replies := make(chan api.WorkflowReply)
		go func() {
			defer close(replies)
			select {
			case call := <-calls:
				done <- endpoint.DispatchPlanning(ctx, host, call, g, func(ctx context.Context, r api.WorkflowReply) error {
					select {
					case replies <- r:
						return nil
					case <-ctx.Done():
						return ctx.Err()
					}
				}, receipt)
			case <-ctx.Done():
				done <- ctx.Err()
			}
		}()
		return a, api.AgentDispatchPortPeer{Dispatch: calls, Reply: replies}, nil
	})
	if err != nil {
		return result, err
	}
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		return result, err
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: a.ProfileId, Version: "1"}, nil).Connect(ctx, clientTransport, nil)
	if err != nil {
		return result, err
	}
	defer cs.Close()
	reply, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: request})
	if err != nil {
		return result, err
	}
	if !allowed {
		if !reply.IsError {
			return result, fmt.Errorf("revoked MCP permitted")
		}
		return result, nil
	}
	if reply.IsError {
		return result, fmt.Errorf("MCP error %+v: %v", reply.Content, <-done)
	}
	if err := json.Unmarshal([]byte(reply.Content[0].(*mcp.TextContent).Text), &result); err != nil {
		return result, err
	}
	receipt <- result
	if err := <-done; err != nil {
		return result, err
	}
	if report := <-reports; len(report.EffectOutcomes) != 2 {
		return result, fmt.Errorf("missing protected publication %+v", report)
	}
	return result, nil
}

func TestLivePlanningMCP(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "records.sqlite"), func(ctx context.Context, g *gateway.OperationGateway) error {
		outcome := "done"
		pin := "immutable"
		g.PlanningRevision = func(_ context.Context, k bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
			rev := pc.PlanningRevision{RevisionKey: "v1", ScenarioNames: []string{"Plan"}, TasksByIdentity: []bc.ImplementationTask{{SourceElement: "Plan", ObservableOutcome: &outcome}}}
			hash, err := bc.PlanningInputIdentity(rev)
			return &rev, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusObserved, EstablishedPin: &pin, PayloadIdentity: &hash}, err
		}
		g.PlanningRules = func(_ context.Context, k bc.PlanningInputReadKey, rules []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
			resolution := pc.PlanningRuleResolutionObservation{Status: pc.AcquisitionStatusEstablished, BoundToAdmittedCall: true, ConfigurationKey: *k.ConfigurationIdentity, PinnedKey: pin, Rules: []bc.ResolvedPlanningRule{{Content: rules[0].Content}}}
			hash, err := bc.PlanningInputIdentity(resolution)
			return resolution, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusObserved, EstablishedPin: &pin, EstablishedConfiguration: k.ConfigurationIdentity, PayloadIdentity: &hash}, err
		}
		start := api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Plan"}}
		if _, err := planningMCP(ctx, t, g, start, false); err != nil {
			return err
		}
		open, err := planningMCP(ctx, t, g, start, true)
		if err != nil || open.Outcome != "configureRules" {
			return fmt.Errorf("open %+v %v", open, err)
		}
		engineer := api.AuthenticatedCaller{ProjectId: "project-1", PrincipalId: "engineer", Role: api.CallerRoleEngineer}
		if _, err := g.ConfigurePlanningRules(ctx, engineer, bc.ConfigurePlanningRules{Rules: []bc.ConfiguredPlanningRule{{Content: "all"}}}); err != nil {
			return err
		}
		retry := api.ContinuePlanning{RequestId: open.RequestId, Corrections: []pc.ScenarioSelectionCorrection{}}
		saved, err := planningMCP(ctx, t, g, retry, true)
		if err != nil || saved.ReturnedPlan == nil || saved.RequestId != open.RequestId || len(saved.ReturnedPlan.Tasks) != 1 {
			return fmt.Errorf("saved %+v %v", saved, err)
		}
		closed, err := planningMCP(ctx, t, g, retry, true)
		if err != nil || closed.Outcome != "refused" {
			return fmt.Errorf("closed %+v %v", closed, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
