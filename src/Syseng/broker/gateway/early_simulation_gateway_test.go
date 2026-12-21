package gateway

import (
	"context"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	designcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEarlySimulationReplyRejectsUncorrelatedExecutionEvidence(t *testing.T) {
	target := brokercontracts.UC01EarlyTarget{
		AttemptId: "attempt-1",
		Revision: contracts.UC01RevisionBinding{
			StageName: "Needs", RevisionKey: "revision-1", Fingerprint: "fingerprint-1",
		},
		ScenarioId: "UC01Probe::Quick",
	}
	started := brokercontracts.UC01EarlyStart{Target: target, RunId: "run-1"}
	baseEvidence := &designcontracts.UC01SimulationEvidence{
		Scenario: designcontracts.UC01AgreedScenario{
			ScenarioId: target.ScenarioId, ObservedRevision: target.Revision,
			Disposition: brokercontracts.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: true,
		},
		Outcome: contracts.UC01OutcomeAccepted,
	}

	for _, test := range []struct {
		name  string
		start *brokercontracts.UC01EarlyStart
		early *designcontracts.UC01SimulationEvidence
	}{
		{
			name: "start belongs to another attempt",
			start: func() *brokercontracts.UC01EarlyStart {
				wrong := started
				wrong.Target.AttemptId = "attempt-2"
				return &wrong
			}(),
		},
		{
			name: "start has no run identity",
			start: func() *brokercontracts.UC01EarlyStart {
				missing := started
				missing.RunId = ""
				return &missing
			}(),
		},
		{
			name:  "terminal evidence has no verified start",
			early: baseEvidence,
		},
		{
			name:  "terminal evidence belongs to another scenario",
			start: &started,
			early: func() *designcontracts.UC01SimulationEvidence {
				wrong := *baseEvidence
				wrong.Scenario.ScenarioId = "UC01Probe::Other"
				return &wrong
			}(),
		},
		{
			name:  "terminal evidence belongs to another revision",
			start: &started,
			early: func() *designcontracts.UC01SimulationEvidence {
				wrong := *baseEvidence
				wrong.Scenario.ObservedRevision.Fingerprint = "fingerprint-2"
				return &wrong
			}(),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
			staged <- &brokercontracts.StagedWorkflowResult{Reply: contracts.EarlySimulationReply{
				Target: target, Outcome: contracts.UC01OutcomeAccepted, Started: test.start, EarlyEvidence: test.early,
			}}
			admission := &EngineerEarlySimulation{
				design:  brokercontracts.WorkflowDispatchPortPeer{Staged: staged},
				pending: &target,
				session: &earlySimulationGatewaySession{target: target, run: &started},
			}
			if _, err := admission.awaitReply(context.Background()); err == nil {
				t.Fatal("accepted early simulation reply with uncorrelated execution evidence")
			}
		})
	}
}

func TestEarlySimulationReplyPreservesVerifiedStartWithoutTerminalEvidence(t *testing.T) {
	target := brokercontracts.UC01EarlyTarget{
		AttemptId: "attempt-1",
		Revision: contracts.UC01RevisionBinding{
			StageName: "Needs", RevisionKey: "revision-1", Fingerprint: "fingerprint-1",
		},
		ScenarioId: "UC01Probe::Quick",
	}
	started := &brokercontracts.UC01EarlyStart{Target: target, RunId: "run-1"}
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	staged <- &brokercontracts.StagedWorkflowResult{Reply: contracts.EarlySimulationReply{
		Target: target, Outcome: contracts.UC01OutcomeUnavailable, Started: started,
		Reason: "the simulator started and attributable terminal evidence is unavailable",
	}}
	admission := &EngineerEarlySimulation{
		design:  brokercontracts.WorkflowDispatchPortPeer{Staged: staged},
		session: &earlySimulationGatewaySession{target: target, run: &brokercontracts.UC01EarlyStart{Target: target, RunId: "run-1"}},
		pending: &target,
	}
	reply, err := admission.awaitReply(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if reply.Started == nil || *reply.Started != *started || reply.EarlyEvidence != nil {
		t.Fatalf("verified start was not preserved independently of terminal evidence: %+v", reply)
	}
}
