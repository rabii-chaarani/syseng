package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func planningCLI(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller, args ...string) (api.PlanningReply, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	requests := make(chan api.EngineerCall)
	replies := make(chan api.WorkflowReply)
	receipt := make(chan api.PlanningReply, 1)
	done := make(chan error, 1)
	go func() {
		defer close(replies)
		done <- broker.DispatchEngineerPlanning(ctx, api.EngineerWorkflowPort{Request: requests, Reply: replies}, c, g, receipt)
	}()
	var writer bytes.Buffer
	var result api.PlanningReply
	err := engineerCli.Run(ctx, append([]string{"plan"}, args...), api.EngineerWorkflowPortPeer{Request: requests, Reply: replies}, &writer)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(writer.Bytes(), &result); err != nil {
		return result, err
	}
	receipt <- result
	return result, <-done
}

func TestLivePlanningCLI(t *testing.T) {
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
		setRevision(g, denseRevision())
		g.PlanningRules = resolvePlanningRules
		configured, err := planningCLI(ctx, g, c, "rules", "--rule", "explicit prerequisites")
		if err != nil || configured.Outcome != "configured" {
			return fmt.Errorf("configure %+v %v", configured, err)
		}
		open, err := planningCLI(ctx, g, c, "start", "--model-revision", "v1", "--scenario-selection", "typo")
		if err != nil || open.Outcome != "unresolvedSelections" {
			return fmt.Errorf("start %+v %v", open, err)
		}
		saved, err := planningCLI(ctx, g, c, "continue", "--request-id", open.RequestId, "--correction", "typo=Task03")
		if err != nil || saved.RequestId != open.RequestId || saved.ReturnedPlan == nil || len(saved.ReturnedPlan.Tasks) != 4 {
			return fmt.Errorf("continue %+v %v", saved, err)
		}
		refused, err := planningCLI(ctx, g, c, "continue", "--request-id", open.RequestId)
		if err != nil || refused.Outcome != "refused" {
			return fmt.Errorf("closed %+v %v", refused, err)
		}
		return nil
	})
}
