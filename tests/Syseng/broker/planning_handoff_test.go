package broker_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestWorkspaceHandoff(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx := t.Context()
	c := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer", ProjectId: "A"}
	store, err := records.OpenPolicyStore(ctx, filepath.Join(t.TempDir(), "workspace.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	d := broker.WorkspaceDelivery{Engineer: c, Reviews: dc.WorkspaceReviews{Records: store, Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return true }}}
	design := dc.ValidatedDesign{Engineer: c, DesignID: "D", Checkpoint: "final", Fingerprint: "assembly", Start: api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task03"}}}
	d.Current = func(context.Context) (dc.ValidatedDesign, error) { return design, nil }
	rules := []bc.ConfiguredPlanningRule{{Content: "all"}}
	cfg := broker.PlanningHostConfig{Profile: "planner", ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }, Evidence: &modeladapter.PlanningEvidenceProjection{
		Scope: bc.EvidenceScope{ProjectId: c.ProjectId, SnapshotId: "v1"}, Revision: denseRevision(),
		RuleBindings: []modeladapter.PlanningRuleBinding{{Configured: rules, Resolved: []bc.ResolvedPlanningRule{{Content: "all"}}}},
	}}
	path := filepath.Join(t.TempDir(), "planning.sqlite")
	var id string
	err = broker.WithPlanningHost(ctx, path, cfg, func(ctx context.Context, h *broker.PlanningHost) error {
		req := make(chan api.EngineerCall, 1)
		rep := make(chan api.WorkflowReply, 1)
		req <- bc.ConfigurePlanningRules{Rules: rules}
		received := make(chan api.PlanningReply, 1)
		if err := h.Engineer(ctx, api.EngineerWorkflowPort{Request: req, Reply: rep}, c, received); err != nil {
			return err
		}
		if (<-rep).(api.PlanningRuleReply).Outcome != "configured" {
			t.Fatal("rules")
		}
		publish := func(_ context.Context, r api.PlanningReply) error {
			if r.ReturnedPlan == nil || len(r.ReturnedPlan.Tasks) != 4 {
				t.Fatalf("plan %+v", r)
			}
			id = r.RequestId
			received <- r
			return nil
		}
		design.Checkpoint = ""
		if h.PlanWorkspace(ctx, d, publish, received) == nil || id != "" {
			t.Fatal("planned before validation")
		}
		design.Checkpoint = "final"
		return h.PlanWorkspace(ctx, d, publish, received)
	})
	if err != nil {
		t.Fatal(err)
	}
	err = broker.WithPlanningHost(ctx, path, cfg, func(ctx context.Context, h *broker.PlanningHost) error {
		writes := 0
		run := func() error { return h.ImplementWorkspace(ctx, d, id, "base") }
		tested, verdict := "delivered", api.UC01OutcomeAccepted
		d.Authorize = func(context.Context, broker.DeliveryReview) error { return nil }
		d.Execute = func(_ context.Context, r broker.DeliveryReview) (string, error) {
			if r.TargetRevision != "base" || r.RequestID != id || len(r.Plan.Tasks) != 4 {
				t.Fatalf("wrong work %+v", r)
			}
			writes++
			return "delivered", nil
		}
		d.Verify = func(context.Context, broker.DeliveryReview, string) (string, api.UC01Outcome, error) {
			return tested, verdict, nil
		}
		if run() == nil || writes != 0 {
			t.Fatal("missing human approval")
		}
		var points []string
		d.Confirm = func(_ context.Context, r broker.DeliveryReview) error { points = append(points, r.Point); return nil }
		if err := run(); err != nil {
			return err
		}
		if !slices.Equal(points, []string{"Planning Implementation", "Implementation"}) || writes != 1 {
			t.Fatalf("approvals %v writes %d", points, writes)
		}
		current, err := d.Reviews.Current(ctx, c)
		if err != nil {
			return err
		}
		_, err = store.SaveWorkspaceSelection(ctx, c, api.ReplaceApprovalPoints{ExpectedRevision: current.PolicyRevision, Selection: api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: []string{}}})
		if err != nil {
			return err
		}
		d.Confirm = nil
		permit := d.Authorize
		d.Authorize = func(context.Context, broker.DeliveryReview) error { return errors.New("denied") }
		if run() == nil || writes != 1 {
			t.Fatal("selection granted access")
		}
		d.Authorize = permit
		tested = "other"
		if run() == nil || writes != 2 {
			t.Fatal("wrong revision completed")
		}
		tested, verdict = "delivered", api.UC01OutcomeFailed
		if run() == nil || writes != 3 {
			t.Fatal("failed tests completed")
		}
		verdict = api.UC01OutcomeAccepted
		d.Verify = func(context.Context, broker.DeliveryReview, string) (string, api.UC01Outcome, error) {
			design.Checkpoint = "changed"
			return tested, verdict, nil
		}
		if run() == nil || writes != 4 {
			t.Fatal("stale validation completed")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
