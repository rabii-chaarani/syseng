package verification_test

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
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
	scope := bc.EvidenceScope{ProjectId: a.Caller.ProjectId, SnapshotId: "v1"}
	outcome := "Plan completes."
	revision := pc.PlanningRevision{
		RevisionKey: scope.SnapshotId, ScenarioNames: []string{"Plan", "Missing", "Declared", "Resolved", "Unordered"},
		DeclaredLinks:         []bc.PrerequisiteLink{{Dependent: "Declared", Prerequisite: "Unknown"}},
		IndeterminateOrderFor: []string{"Unordered"},
		TasksByIdentity:       []bc.ImplementationTask{{SourceElement: "Plan", ObservableOutcome: &outcome}},
	}
	rules := []bc.ConfiguredPlanningRule{{Content: "all"}}
	config := broker.PlanningHostConfig{
		Profile:       a.ProfileId,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
		Evidence: &modeladapter.PlanningEvidenceProjection{
			Scope: scope, Revision: revision,
			RuleBindings: []modeladapter.PlanningRuleBinding{{
				Configured: rules,
				Resolved:   []bc.ResolvedPlanningRule{{Content: "all", PrerequisiteLinks: []bc.PrerequisiteLink{{Dependent: "Resolved", Prerequisite: "Unknown"}}}},
			}},
		},
	}
	for _, op := range []string{"syseng_plan_start", "syseng_plan_continue"} {
		config.Policies = append(config.Policies, records.CurrentAttemptPolicyConfig{Caller: a.Caller, Operation: op, PolicyRevision: p.PolicyRevision, Workflow: p.Workflow, Step: p.Step, RequiredTool: op, RequiredStep: p.RequiredStep, StepPermits: true})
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
		// Missing tasks are evidence for the selected scope, not a host startup error.
		for _, selection := range []string{"Missing", "Declared", "Resolved", "Unordered"} {
			requests <- api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{selection}}
			if err := h.Engineer(ctx, api.EngineerWorkflowPort{Request: requests, Reply: replies}, engineer, make(chan api.PlanningReply)); err != nil {
				return err
			}
			gap := (<-replies).(api.PlanningReply)
			if gap.Outcome != "blockingModelGap" || gap.ReturnedPlan != nil || len(gap.Details) == 0 {
				return fmt.Errorf("%s gap: %+v", selection, gap)
			}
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

func TestPlanningHostKeepsExistingReaderConstructor(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	config := broker.PlanningHostConfig{
		Profile:       "planning-profile",
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
		Revision: func(context.Context, bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
			return nil, bc.PlanningInputReadReceipt{}, nil
		},
		Rules: func(context.Context, bc.PlanningInputReadKey, []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
			return pc.PlanningRuleResolutionObservation{}, bc.PlanningInputReadReceipt{}, nil
		},
	}
	if err := broker.WithPlanningHost(ctx, filepath.Join(t.TempDir(), "planning.sqlite"), config, func(_ context.Context, h *broker.PlanningHost) error {
		if h == nil {
			return fmt.Errorf("planning host was not constructed")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPlanningHostRejectsMixedReaderSources(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	scope := bc.EvidenceScope{ProjectId: "project-a", SnapshotId: "v1"}
	config := broker.PlanningHostConfig{
		Profile:       "planning-profile",
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
		Evidence: &modeladapter.PlanningEvidenceProjection{
			Scope: scope, Revision: pc.PlanningRevision{RevisionKey: scope.SnapshotId},
		},
		Revision: func(context.Context, bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
			return nil, bc.PlanningInputReadReceipt{}, nil
		},
		Rules: func(context.Context, bc.PlanningInputReadKey, []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
			return pc.PlanningRuleResolutionObservation{}, bc.PlanningInputReadReceipt{}, nil
		},
	}
	called := false
	err := broker.WithPlanningHost(t.Context(), filepath.Join(t.TempDir(), "planning.sqlite"), config, func(context.Context, *broker.PlanningHost) error {
		called = true
		return nil
	})
	if err == nil || called {
		t.Fatalf("mixed immutable evidence and callback readers were accepted: called=%t, err=%v", called, err)
	}
}

func TestPlanningHostKeepsAdmissionDisabledByDefault(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "0")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	scope := bc.EvidenceScope{ProjectId: "project-a", SnapshotId: "v1"}
	config := broker.PlanningHostConfig{
		Profile:       "planning-profile",
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
		Evidence: &modeladapter.PlanningEvidenceProjection{
			Scope: scope, Revision: pc.PlanningRevision{RevisionKey: scope.SnapshotId},
		},
	}
	called := false
	err := broker.WithPlanningHost(t.Context(), filepath.Join(t.TempDir(), "planning.sqlite"), config, func(context.Context, *broker.PlanningHost) error {
		called = true
		return nil
	})
	if err == nil || called {
		t.Fatalf("disabled Planning host was constructed: called=%t, err=%v", called, err)
	}
}

func TestLivePlanningHostPinnedAbsenceAcrossRestart(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "planning.sqlite")
	caller := api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "engineer", Role: api.CallerRoleEngineer}
	outcome := "complete"
	config := func(revisionKey string, absent []string) broker.PlanningHostConfig {
		scope := bc.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: revisionKey}
		return broker.PlanningHostConfig{
			Profile:       "test",
			ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
			Evidence: &modeladapter.PlanningEvidenceProjection{
				Scope: scope,
				Revision: pc.PlanningRevision{
					RevisionKey:     revisionKey,
					ScenarioNames:   []string{"Plan"},
					TasksByIdentity: []bc.ImplementationTask{{SourceElement: "Plan", ObservableOutcome: &outcome}},
				},
				AbsentRevisionKeys: absent,
			},
		}
	}
	call := func(h *broker.PlanningHost, request api.EngineerCall) (api.PlanningReply, error) {
		requests := make(chan api.EngineerCall, 1)
		replies := make(chan api.WorkflowReply, 1)
		requests <- request
		if err := h.Engineer(ctx, api.EngineerWorkflowPort{Request: requests, Reply: replies}, caller, make(chan api.PlanningReply)); err != nil {
			return api.PlanningReply{}, err
		}
		return (<-replies).(api.PlanningReply), nil
	}
	var id string
	if err := broker.WithPlanningHost(ctx, path, config("v1", nil), func(_ context.Context, h *broker.PlanningHost) error {
		open, err := call(h, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Plan"}})
		if err != nil || open.Outcome != "configureRules" || open.RequestId == "" {
			return fmt.Errorf("open request: %+v %v", open, err)
		}
		id = open.RequestId
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := broker.WithPlanningHost(ctx, path, config("v2", []string{"v1"}), func(_ context.Context, h *broker.PlanningHost) error {
		absent, err := call(h, api.ContinuePlanning{RequestId: id})
		if err != nil || absent.RequestId != id || absent.Outcome != "unavailableRevision" || !slices.Equal(absent.Details, []string{"v1"}) || absent.ReturnedPlan != nil {
			return fmt.Errorf("authoritatively absent v1 did not close original request: %+v %v", absent, err)
		}
		closed, err := call(h, api.ContinuePlanning{RequestId: id})
		if err != nil || closed.Outcome != "refused" {
			return fmt.Errorf("absent request remained open: %+v %v", closed, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
