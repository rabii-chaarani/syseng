package gateway

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEarlySessionRetirement(t *testing.T) {
	target := bc.UC01EarlyTarget{AttemptId: "current", ScenarioId: "pump"}
	staged := make(chan *bc.StagedWorkflowResult, 1)
	gateway := EngineerEarlySimulation{pending: &target, session: &earlySimulationGatewaySession{target: target}, design: bc.WorkflowDispatchPortPeer{Staged: staged}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := gateway.awaitReply(ctx); err == nil || gateway.session != nil || gateway.pending == nil {
		t.Fatal("cancellation must retain only the reply drain, never launch authority")
	}
}

func TestEarlyReplyRequiresIndependentObservation(t *testing.T) {
	target := bc.UC01EarlyTarget{AttemptId: "current", ScenarioId: "pump"}
	observed := &bc.UC01EarlyStart{Target: target, RunId: "observed"}
	for _, run := range []*bc.UC01EarlyStart{nil, observed} {
		staged := make(chan *bc.StagedWorkflowResult, 1)
		gateway := EngineerEarlySimulation{pending: &target, session: &earlySimulationGatewaySession{target: target, run: run}, design: bc.WorkflowDispatchPortPeer{Staged: staged}}
		staged <- &bc.StagedWorkflowResult{Reply: api.EarlySimulationReply{Target: target, Started: &bc.UC01EarlyStart{Target: target, RunId: "invented"}}}
		if _, err := gateway.awaitReply(t.Context()); err == nil {
			t.Error("unobserved start accepted")
		}
	}
}
