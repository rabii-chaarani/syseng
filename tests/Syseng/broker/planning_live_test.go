package broker_test

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func livePlanning(t *testing.T, run func(context.Context, *gateway.OperationGateway, api.AuthenticatedCaller) error) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	err := broker.WithGovernedRecords(t.Context(), filepath.Join(t.TempDir(), "plan.sqlite"), func(ctx context.Context, g *gateway.OperationGateway) error {
		return run(ctx, g, api.AuthenticatedCaller{ProjectId: "A", PrincipalId: "one", Role: api.CallerRoleEngineer})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLivePlanningAdmission(t *testing.T) {
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
		g.PlanningRevision = func(_ context.Context, k bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
			if k.Kind != bc.PlanningInputReadKindRequestedRevision || k.RevisionKey == nil || *k.RevisionKey != "missing" || k.Exchange.InvocationId == "" || k.PlanningRequestId == "" {
				return nil, bc.PlanningInputReadReceipt{}, fmt.Errorf("unscoped revision query %+v", k)
			}
			return nil, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusVerifiedAbsent}, nil
		}
		start := api.StartPlanning{ModelRevision: "missing", ScenarioSelections: []string{"Review"}}
		ids := map[string]bool{}
		for _, role := range []api.CallerRole{api.CallerRoleEngineer, api.CallerRoleEngineer, api.CallerRoleAgent} {
			c.Role = role
			reply, _, err := g.StartPlanningForDelivery(ctx, c, start)
			if err != nil || reply.RequestId == "" || ids[reply.RequestId] || reply.Outcome != "unavailableRevision" || reply.ReturnedPlan != nil || !slices.Equal(reply.Details, []string{"missing"}) {
				return fmt.Errorf("fresh request %+v, %v", reply, err)
			}
			ids[reply.RequestId] = true
			for _, who := range []api.AuthenticatedCaller{c, {Role: role, PrincipalId: "two", ProjectId: "A"}, {Role: role, PrincipalId: "one", ProjectId: "B"}} {
				retry, err := g.ContinuePlanning(ctx, who, api.ContinuePlanning{RequestId: reply.RequestId})
				if err != nil || retry.RequestId != reply.RequestId || retry.Outcome != "refused" || retry.ReturnedPlan != nil {
					return fmt.Errorf("closed or foreign %+v, %v", retry, err)
				}
			}
		}
		t.Setenv("SYSENG_ENABLE_PLAN_START", "0")
		if _, _, err := g.StartPlanningForDelivery(ctx, c, start); err == nil {
			return fmt.Errorf("disabled start accepted")
		}
		return nil
	})
}

func setRevision(g *gateway.OperationGateway, revision pc.PlanningRevision) {
	g.PlanningRevision = func(_ context.Context, k bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
		hash, err := bc.PlanningInputIdentity(revision)
		pin := "immutable"
		if k.PinnedRevisionKey != nil && *k.PinnedRevisionKey != pin {
			return nil, bc.PlanningInputReadReceipt{}, fmt.Errorf("changed pin")
		}
		return &revision, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusObserved, PayloadIdentity: &hash, EstablishedPin: &pin}, err
	}
}

func TestLivePlanningCorrections(t *testing.T) {
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
		setRevision(g, pc.PlanningRevision{RevisionKey: "v1", ScenarioNames: []string{"Keep", "Replace", "Other"}})
		reply, _, err := g.StartPlanningForDelivery(ctx, c, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Keep", "invalid", "typo"}})
		if err != nil || reply.Outcome != "unresolvedSelections" || !slices.Equal(reply.Details, []string{"invalid", "typo"}) {
			return fmt.Errorf("missing selections %+v, %v", reply, err)
		}
		id := reply.RequestId
		for index, correction := range []pc.ScenarioSelectionCorrection{{UnresolvedSelection: "typo", ReplacementSelection: "Replace"}, {UnresolvedSelection: "invalid", ReplacementSelection: "Other"}} {
			reply, err = g.ContinuePlanning(ctx, c, api.ContinuePlanning{RequestId: id, Corrections: []pc.ScenarioSelectionCorrection{correction}})
			if err != nil || reply.RequestId != id || reply.Outcome != []string{"unresolvedSelections", "configureRules"}[index] {
				return fmt.Errorf("correction %+v, %v", reply, err)
			}
		}
		g.PlanningRules = func(_ context.Context, k bc.PlanningInputReadKey, rules []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
			blocker := "blocked " + rules[0].Content
			observation := pc.PlanningRuleResolutionObservation{PinnedKey: *k.PinnedRevisionKey, ConfigurationKey: *k.ConfigurationIdentity, Status: pc.AcquisitionStatusEstablished, BoundToAdmittedCall: true, Blocker: &blocker}
			hash, err := bc.PlanningInputIdentity(observation)
			return observation, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusObserved, PayloadIdentity: &hash, EstablishedConfiguration: k.ConfigurationIdentity, EstablishedPin: k.PinnedRevisionKey}, err
		}
		for _, rule := range []string{"one", "two"} {
			if _, err := g.ConfigurePlanningRules(ctx, c, bc.ConfigurePlanningRules{Rules: []bc.ConfiguredPlanningRule{{Content: rule}}}); err != nil {
				return err
			}
			reply, err = g.ContinuePlanning(ctx, c, api.ContinuePlanning{RequestId: id})
			if err != nil || reply.RequestId != id || reply.Outcome != "ruleBlocker" || !slices.Equal(reply.Details, []string{"blocked " + rule}) {
				return fmt.Errorf("retry %+v, %v", reply, err)
			}
		}
		g.Records.Selection <- &bc.RecordSelection{Caller: c, RequestId: &id}
		stored := (<-g.Records.Records).Planning
		if stored == nil || stored.ModelRevision != "v1" || stored.Closed || !slices.Equal(stored.ScenarioSelections, []string{"Keep", "Replace", "Other"}) {
			return fmt.Errorf("accepted %+v", stored)
		}
		return nil
	})
}
