package broker_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func planningDeliveryFixture(t *testing.T) (broker.WorkspaceDelivery, *planningFixture) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx := t.Context()
	c := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "local-engineer", ProjectId: "A"}
	store, err := records.OpenPolicyStore(ctx, filepath.Join(t.TempDir(), "workspace.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	d := broker.WorkspaceDelivery{Engineer: c, Reviews: dc.WorkspaceReviews{Records: store, Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return true }}}
	design := planningSnapshot(t, store, c)
	d.Reviews.Design = planningReader(t, design)
	d, err = d.WithQualification(d.Reviews.Design.Qualification)
	if err != nil {
		t.Fatal(err)
	}
	return d, design
}

func TestWorkspaceHandoff(t *testing.T) {
	d, design := planningDeliveryFixture(t)
	ctx := t.Context()
	outcome := "tested"
	rules := []bc.ConfiguredPlanningRule{{Content: "all"}}
	cfg := broker.PlanningHostConfig{Profile: "planner", ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }, Evidence: &modeladapter.PlanningEvidenceProjection{
		Scope: bc.EvidenceScope{ProjectId: "A", SnapshotId: "v1"}, Revision: pc.PlanningRevision{RevisionKey: "v1", ScenarioNames: []string{"Task03"}, TasksByIdentity: []bc.ImplementationTask{{SourceElement: "Task03", ObservableOutcome: &outcome}}},
		RuleBindings: []modeladapter.PlanningRuleBinding{{Configured: rules, Resolved: []bc.ResolvedPlanningRule{{Content: "all"}}}},
	}}
	path := filepath.Join(t.TempDir(), "planning.sqlite")
	var id string
	err := broker.WithPlanningHost(ctx, path, cfg, func(ctx context.Context, h *broker.PlanningHost) error {
		var err error
		id, err = saveWorkspacePlan(t, h, d, design, rules)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = broker.WithPlanningHost(ctx, path, cfg, func(ctx context.Context, h *broker.PlanningHost) error {
		return checkWorkspaceImplementation(t, h, d, id)
	})
	if err != nil {
		t.Fatal(err)
	}
}
