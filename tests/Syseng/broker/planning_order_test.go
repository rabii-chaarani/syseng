package broker_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func resolvePlanningRules(_ context.Context, k bc.PlanningInputReadKey, rules []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
	result := pc.PlanningRuleResolutionObservation{BoundToAdmittedCall: true, Status: pc.AcquisitionStatusEstablished, ConfigurationKey: *k.ConfigurationIdentity, PinnedKey: *k.PinnedRevisionKey}
	for _, rule := range rules {
		result.Rules = append(result.Rules, bc.ResolvedPlanningRule{Content: rule.Content})
	}
	hash, err := bc.PlanningInputIdentity(result)
	return result, bc.PlanningInputReadReceipt{Read: k, EstablishedPin: k.PinnedRevisionKey, EstablishedConfiguration: k.ConfigurationIdentity, Status: bc.PlanningInputReadStatusObserved, PayloadIdentity: &hash}, err
}

func denseRevision() pc.PlanningRevision {
	revision := pc.PlanningRevision{RevisionKey: "v1"}
	for i := range 18 {
		name := fmt.Sprintf("Task%02d", i)
		for _, prior := range revision.ScenarioNames {
			revision.DeclaredLinks = append(revision.DeclaredLinks, bc.PrerequisiteLink{Dependent: name, Prerequisite: prior})
		}
		revision.ScenarioNames = append(revision.ScenarioNames, name)
		outcome := "completed " + name
		revision.TasksByIdentity = append(revision.TasksByIdentity, bc.ImplementationTask{SourceElement: name, ObservableOutcome: &outcome, Actions: []string{"action"}, Components: []string{"component"}, Interfaces: []string{"shared"}, VerificationCases: []string{"case"}})
	}
	return revision
}

func TestLivePlanningOrder(t *testing.T) {
	g := &gateway.OperationGateway{}
	rev := denseRevision()
	setRevision(g, rev)
	config := func(_ context.Context, k bc.PlanningInputReadKey) (*bc.ProjectRecordsResult, error) {
		rules := []bc.ConfiguredPlanningRule{{Content: "explicit prerequisites"}}
		hash, err := bc.PlanningInputIdentity(rules)
		return &bc.ProjectRecordsResult{ConfiguredRules: rules, PlanningRead: &bc.PlanningInputReadReceipt{Read: k, EstablishedPin: k.PinnedRevisionKey, Status: bc.PlanningInputReadStatusObserved, PayloadIdentity: &hash, EstablishedConfiguration: &hash}}, err
	}
	for i, names := range [][]string{{"Task17", "Task12"}, {"Task12", "Task17"}} {
		proof := bc.PlanningAdmissionProof{Caller: api.AuthenticatedCaller{Role: api.CallerRoleAgent, ProjectId: "A", PrincipalId: "one"}, RequestIdentity: fmt.Sprint(i), Exchange: bc.EvidenceExchange{InvocationId: fmt.Sprint(i), RequestId: "admission"}}
		owner := planning.AcceptedInput{}
		result, err := owner.Evaluate(t.Context(), proof, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: names}, nil, planning.InputReaders{Revision: g.PlanningRevision, Configuration: config, Resolution: resolvePlanningRules})
		if err != nil || result.Record == nil || result.Record.Closed || result.Record.Plan == nil || result.ReturnedPlan != nil || len(result.Record.Plan.Tasks) != 18 {
			t.Fatalf("private candidate %+v, %v", result, err)
		}
		for j, task := range result.Record.Plan.Tasks {
			if task.SourceElement != rev.ScenarioNames[j] || !slices.Equal(task.Prerequisites, rev.ScenarioNames[:j]) || task.ObservableOutcome == nil || *task.ObservableOutcome != "completed "+task.SourceElement || !slices.Equal(task.Actions, []string{"action"}) || !slices.Equal(task.Components, []string{"component"}) || !slices.Equal(task.Interfaces, []string{"shared"}) || !slices.Equal(task.VerificationCases, []string{"case"}) {
				t.Fatalf("ordered task %d %+v", j, task)
			}
		}
	}
}

func TestLivePlanningGap(t *testing.T) {
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
		g.PlanningRules = resolvePlanningRules
		if _, err := g.ConfigurePlanningRules(ctx, c, bc.ConfigurePlanningRules{Rules: []bc.ConfiguredPlanningRule{{Content: "explicit prerequisites"}}}); err != nil {
			return err
		}
		for _, cycle := range []bool{false, true} {
			rev := denseRevision()
			if cycle {
				rev.DeclaredLinks = append(rev.DeclaredLinks, bc.PrerequisiteLink{Dependent: "Task02", Prerequisite: "Task03"})
			} else {
				rev.TasksByIdentity[2].ObservableOutcome = nil
			}
			setRevision(g, rev)
			reply, deliver, err := g.StartPlanningForDelivery(ctx, c, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task00", "Task03"}})
			if err != nil || reply.Outcome != "blockingModelGap" || len(reply.Details) == 0 || reply.ReturnedPlan != nil || deliver != nil {
				return fmt.Errorf("gap %+v, %v", reply, err)
			}
			retry, err := g.ContinuePlanning(ctx, c, api.ContinuePlanning{RequestId: reply.RequestId})
			if err != nil || retry.Outcome != "refused" || retry.ReturnedPlan != nil {
				return fmt.Errorf("closed %+v, %v", retry, err)
			}
		}
		return nil
	})
}
