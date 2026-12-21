package broker_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLivePlanningInterruptedInputs(t *testing.T) {
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
		setRevision(g, denseRevision())
		original := g.PlanningRevision
		var abortedID string
		start := api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task00", "unknown"}}
		g.PlanningRevision = func(ctx context.Context, k bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
			abortedID = k.PlanningRequestId
			rev, receipt, err := original(ctx, k)
			receipt.EstablishedConfiguration = receipt.EstablishedPin
			return rev, receipt, err
		}
		aborted, _, err := g.StartPlanningForDelivery(ctx, c, start)
		if err == nil || aborted.RequestId != "" || aborted.Outcome != "" {
			return fmt.Errorf("contradictory revision accepted %+v", aborted)
		}
		g.Records.Selection <- &bc.RecordSelection{Caller: c, RequestId: &abortedID}
		if stored := (<-g.Records.Records).Planning; stored != nil {
			return fmt.Errorf("aborted start persisted %+v", stored)
		}
		g.PlanningRevision = original
		accepted, _, err := g.StartPlanningForDelivery(ctx, c, start)
		if err != nil || accepted.Outcome != "unresolvedSelections" {
			return fmt.Errorf("open %+v %v", accepted, err)
		}
		retry := api.ContinuePlanning{RequestId: accepted.RequestId, Corrections: []pc.ScenarioSelectionCorrection{{UnresolvedSelection: "unknown", ReplacementSelection: "Task02"}}}
		if _, err := g.ConfigurePlanningRules(ctx, c, bc.ConfigurePlanningRules{Rules: []bc.ConfiguredPlanningRule{{Content: "current"}}}); err != nil {
			return err
		}
		for _, mode := range []string{"revision", "missing", "stale", "altered", "contradictory", "incomplete"} {
			g.PlanningRevision = original
			if mode == "revision" {
				g.PlanningRevision = nil
			}
			g.PlanningRules = func(ctx context.Context, k bc.PlanningInputReadKey, rules []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
				if mode == "missing" {
					return pc.PlanningRuleResolutionObservation{}, bc.PlanningInputReadReceipt{}, context.DeadlineExceeded
				}
				if mode == "altered" {
					rules[0].Content = "changed"
				}
				result, receipt, err := resolvePlanningRules(ctx, k, rules)
				blocker := "cannot resolve"
				result.Blocker = &blocker
				if mode == "stale" {
					receipt.Read.Exchange.InvocationId = "prior"
				}
				if mode == "contradictory" {
					receipt.AcceptedPhase = bc.AcceptedPlanningReadPhaseClosed
				}
				if mode == "incomplete" {
					result.Blocker = nil
					result.Rules = nil
				}
				hash, _ := bc.PlanningInputIdentity(result)
				receipt.PayloadIdentity = &hash
				return result, receipt, err
			}
			reply, err := g.ContinuePlanning(ctx, c, retry)
			if err == nil || reply.RequestId != "" || reply.Outcome != "" || reply.ReturnedPlan != nil {
				return fmt.Errorf("interruption %s leaked %+v", mode, reply)
			}
			g.Records.Selection <- &bc.RecordSelection{Caller: c, RequestId: &accepted.RequestId}
			record := (<-g.Records.Records).Planning
			if record == nil || record.Closed || !slices.Equal(record.ScenarioSelections, start.ScenarioSelections) || !slices.Equal(record.UnresolvedSelections, []string{"unknown"}) {
				return fmt.Errorf("%s changed record %+v", mode, record)
			}
		}
		if _, err := g.ConfigurePlanningRules(ctx, c, bc.ConfigurePlanningRules{}); err != nil {
			return err
		}
		reply, err := g.ContinuePlanning(ctx, c, retry)
		if err != nil || reply.Outcome != "configureRules" || reply.RequestId != accepted.RequestId {
			return fmt.Errorf("resume %+v %v", reply, err)
		}
		return nil
	})
}
