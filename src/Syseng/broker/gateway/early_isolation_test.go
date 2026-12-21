package gateway

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEarlyAdmissionProject(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "reviewer", ProjectId: "plant", Role: api.CallerRoleEngineer}
	target := bc.UC01EarlyTarget{AttemptId: "attempt", Revision: api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "v1", Fingerprint: "fp"}, ScenarioId: "Pump::Run"}
	agreement := acceptedEarlyScenario(bc.EvidenceScope{ProjectId: "other", SnapshotId: "pin"}, "model.sysml", target)
	s := newEarlySimulationGatewaySession(bc.WorkflowDispatch{InvocationId: "first", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: func(context.Context, api.AuthenticatedCaller, bc.UC01EarlyTarget) (*bc.UC01ScenarioAgreementRecord, error) {
			return &bc.UC01ScenarioAgreementRecord{Accepted: agreement}, nil
		},
	})
	intent := bc.UC01EarlyIntent{Target: target, Requester: bc.UC01ActorEngineer, ExplicitlyRequested: boolPointer(true), AuthenticatedAndAuthorized: boolPointer(true)}
	selected := bc.UC01EarlySelection{Target: target, Scenario: &agreement.Verified.Terms.Request}
	if s.admit(t.Context(), bc.EarlySimulationAdmission{Selected: selected, Intent: intent, AtSelection: agreement}).Admitted != nil {
		t.Fatal("admitted agreement belonging to another project")
	}
}

func TestEarlyTerminalIsolation(t *testing.T) {
	target := bc.UC01EarlyTarget{AttemptId: "attempt", ScenarioId: "Pump::Run"}
	run := bc.UC01EarlyStart{Target: target, RunId: "run"}
	scope := bc.EvidenceScope{ProjectId: "plant", SnapshotId: "pin"}
	runner := func(ctx context.Context, port bc.ModelEvidencePort) error {
		for call := range port.Request {
			port.Result <- bc.ModelEvidenceResult{Scope: scope, Exchange: call.Exchange, EarlySimulationTerminal: &bc.UC01EarlyTerminal{Run: run, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: boolPointer(false)}}
		}
		return nil
	}
	session := newEarlySimulationGatewaySession(bc.WorkflowDispatch{InvocationId: "first"}, target, scope.ProjectId, EarlySimulationProviders{ModelRunner: runner})
	session.run = &run
	session.accepted = acceptedEarlyScenario(scope, "model.sysml", target)
	session.model = newEarlyModelEvidenceSession(t.Context(), runner)
	calls := make(chan *bc.EarlySimulationCall, 1)
	receipts := make(chan *bc.EarlySimulationReceipt)
	staged := make(chan *bc.StagedWorkflowResult, 1)
	gateway := EngineerEarlySimulation{session: session, pending: &target, design: bc.WorkflowDispatchPortPeer{EarlySimulationCall: calls, EarlySimulationReceipt: receipts, Staged: staged}}
	calls <- &bc.EarlySimulationCall{Exchange: bc.EvidenceExchange{InvocationId: "first", RequestId: "terminal"}, TerminalLookup: &bc.EarlySimulationTerminalLookup{Run: run}}
	done := make(chan error, 1)
	go func() { _, err := gateway.awaitReply(t.Context()); done <- err }()
	receipt := <-receipts
	*receipt.TerminalLookup.Terminal.ExpectedBehaviourObserved = true
	scenario := dc.UC01AgreedScenario{ScenarioId: target.ScenarioId, Request: api.SimulationRequest{ScenarioName: target.ScenarioId}, ObservedRevision: target.Revision, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: true}
	staged <- &bc.StagedWorkflowResult{Reply: api.EarlySimulationReply{Target: target, Started: &run, EarlyEvidence: &dc.UC01SimulationEvidence{Scenario: scenario}}}
	if <-done == nil {
		t.Fatal("a changed receipt replaced the independent negative observation")
	}
}
