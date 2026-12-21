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

func TestLivePlanningHost(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	a := agentAttempt("start", "syseng_plan_start")
	p := storedPolicy(a, true)
	config := broker.PlanningHostConfig{Profile: a.ProfileId, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
	for _, op := range []string{"syseng_plan_start", "syseng_plan_continue"} {
		config.Policies = append(config.Policies, records.CurrentAttemptPolicyConfig{Caller: a.Caller, Operation: op, PolicyRevision: p.PolicyRevision, Workflow: p.Workflow, Step: p.Step, RequiredTool: op, RequiredStep: p.RequiredStep, StepPermits: true})
	}
	config.Revision = func(_ context.Context, k bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
		outcome, pin := "verified", "pinned"
		revision := pc.PlanningRevision{RevisionKey: "v1", ScenarioNames: []string{"Plan"}, TasksByIdentity: []bc.ImplementationTask{{SourceElement: "Plan", ObservableOutcome: &outcome}}}
		hash, err := bc.PlanningInputIdentity(revision)
		return &revision, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusObserved, EstablishedPin: &pin, PayloadIdentity: &hash}, err
	}
	config.Rules = func(_ context.Context, k bc.PlanningInputReadKey, rules []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
		result := pc.PlanningRuleResolutionObservation{Status: pc.AcquisitionStatusEstablished, BoundToAdmittedCall: true, PinnedKey: *k.PinnedRevisionKey, ConfigurationKey: *k.ConfigurationIdentity, Rules: []bc.ResolvedPlanningRule{{Content: rules[0].Content}}}
		hash, err := bc.PlanningInputIdentity(result)
		return result, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusObserved, PayloadIdentity: &hash, EstablishedPin: k.PinnedRevisionKey, EstablishedConfiguration: k.ConfigurationIdentity}, err
	}
	path := filepath.Join(t.TempDir(), "planning.sqlite")
	var received api.PlanningReply
	err := broker.WithPlanningHost(ctx, path, config, func(ctx context.Context, h *broker.PlanningHost) error {
		engineer := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer", ProjectId: a.Caller.ProjectId}
		requests := make(chan api.EngineerCall, 1)
		replies := make(chan api.WorkflowReply, 1)
		requests <- bc.ConfigurePlanningRules{Rules: []bc.ConfiguredPlanningRule{{Content: "all"}}}
		if err := h.Engineer(ctx, api.EngineerWorkflowPort{Request: requests, Reply: replies}, engineer, make(chan api.PlanningReply)); err != nil {
			return err
		}
		if (<-replies).(api.PlanningRuleReply).Outcome != "configured" {
			return fmt.Errorf("configuration failed")
		}
		start := api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Plan"}}
		op, fp, err := gateway.BindCatalogCall(start)
		if err != nil {
			return err
		}
		a.Operation = op
		a.RequestFingerprint = &fp
		host, _ := hostForAttempt(a)
		receipt := make(chan api.PlanningReply)
		close(receipt)
		err = h.Agent(ctx, host, api.AgentDispatch{Attempt: a, Request: start}, func(_ context.Context, r api.WorkflowReply) error { received = r.(api.PlanningReply); return nil }, receipt)
		if err == nil || received.ReturnedPlan == nil {
			return fmt.Errorf("missing independent receipt %+v %v", received, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = broker.WithPlanningHost(ctx, path, config, func(ctx context.Context, h *broker.PlanningHost) error {
		if err := h.Receipt(ctx, a.Caller, received); err != nil {
			return err
		}
		retry := api.ContinuePlanning{RequestId: received.RequestId, Corrections: []pc.ScenarioSelectionCorrection{}}
		op, fp, err := gateway.BindCatalogCall(retry)
		if err != nil {
			return err
		}
		a.AttemptId = "retry"
		a.Operation = op
		a.ActualRoute = op
		a.RequestFingerprint = &fp
		host, _ := hostForAttempt(a)
		return h.Agent(ctx, host, api.AgentDispatch{Attempt: a, Request: retry}, func(_ context.Context, r api.WorkflowReply) error {
			if reply := r.(api.PlanningReply); reply.Outcome != "refused" || reply.ReturnedPlan != nil {
				return fmt.Errorf("closed retry %+v", reply)
			}
			return nil
		}, make(chan api.PlanningReply))
	})
	if err != nil {
		t.Fatal(err)
	}
}
