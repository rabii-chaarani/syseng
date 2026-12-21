package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	designcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestAuthenticatedEarlySimulationUsesTypedPortAndRetainsStartOnTerminalLoss(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	proof := earlySimulationProof(t, ctx)
	target := proof.Target()
	calls := make(chan *brokercontracts.EarlySimulationCall)
	receipts := make(chan *brokercontracts.EarlySimulationReceipt)
	port := brokercontracts.WorkflowDispatchPort{EarlySimulationCall: calls, EarlySimulationReceipt: receipts}
	selection := currentEarlyScenario(target)
	var received []brokercontracts.EarlySimulationCall
	serverDone := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				serverDone <- ctx.Err()
				return
			case call := <-calls:
				if call == nil {
					serverDone <- nil
					return
				}
				received = append(received, *call)
				response := &brokercontracts.EarlySimulationReceipt{Exchange: call.Exchange}
				switch {
				case call.Admission != nil:
					response.Admission = &brokercontracts.EarlySimulationAdmissionReceipt{Admitted: &target}
				case call.Launch != nil:
					response.Launch = &brokercontracts.EarlySimulationLaunchReceipt{ObservedStart: &brokercontracts.UC01EarlyStart{Target: target, RunId: "run-1"}}
				case call.TerminalLookup != nil:
					// An empty terminal receipt models a lost observation after a verified start.
					response.TerminalLookup = &brokercontracts.EarlySimulationTerminalReceipt{}
				default:
					serverDone <- nil
					return
				}
				select {
				case <-ctx.Done():
					serverDone <- ctx.Err()
					return
				case receipts <- response:
				}
			}
		}
	}()

	invocation, err := NewAuthenticatedEarlySimulation(proof, EarlySimulationProviderSource{
		SelectCurrent: func(_ context.Context, caller contracts.AuthenticatedCaller, requested brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01EarlySelection, *brokercontracts.UC01AcceptedEarlyScenario, error) {
			if caller != proof.Dispatch().Caller || requested != target {
				return nil, nil, nil
			}
			return &selection.selected, selection.accepted, nil
		},
		Port: port,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := invocation.Start(ctx); err != nil {
		t.Fatal(err)
	}
	snapshot, err := invocation.SendUC01EarlyTarget(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.State != "unavailable" {
		t.Fatalf("terminal loss state %q, want unavailable", snapshot.State)
	}
	started, err := modelvalue.ToGo[*brokercontracts.UC01EarlyStart](snapshot.Slots["started"], nil)
	if err != nil || started == nil || *started != (brokercontracts.UC01EarlyStart{Target: target, RunId: "run-1"}) {
		t.Fatalf("verified start was not retained: %+v, %v", started, err)
	}
	evidence, err := modelvalue.ToGo[*designcontracts.UC01SimulationEvidence](snapshot.Slots["earlyEvidence"], nil)
	if err != nil || evidence != nil {
		t.Fatalf("terminal evidence should be absent: %+v, %v", evidence, err)
	}
	if len(received) != 3 || received[0].Admission == nil || received[1].Launch == nil || received[2].TerminalLookup == nil {
		t.Fatalf("unexpected early operation sequence: %+v", received)
	}
	seen := map[string]bool{}
	for _, call := range received {
		if call.Exchange.InvocationId != proof.Dispatch().InvocationId || call.Exchange.RequestId == "" || seen[call.Exchange.RequestId] {
			t.Fatalf("early operation was not uniquely correlated to the admitted attempt: %+v", call.Exchange)
		}
		seen[call.Exchange.RequestId] = true
	}
	if !reflect.DeepEqual(received[0].Admission.Selected, selection.selected) || received[0].Admission.AtSelection == nil ||
		received[0].Admission.AtSelection.Verified.Terms.Request.ScenarioName != selection.accepted.Verified.Terms.Request.ScenarioName {
		var got *brokercontracts.UC01AcceptedEarlyScenario
		if received[0].Admission != nil {
			got = received[0].Admission.AtSelection
		}
		t.Fatalf("selection-time agreement was not retained for admission: got=%#v want=%#v", got, selection.accepted)
	}
	cancel()
	if err := <-serverDone; err != context.Canceled {
		t.Fatal(err)
	}
}

func TestAuthenticatedEarlySimulationBlocksStaleAgreementBeforeGatewayEffect(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	proof := earlySimulationProof(t, ctx)
	requested := proof.Target()
	stale := requested
	stale.Revision.Fingerprint = "stale-fingerprint"
	calls := make(chan *brokercontracts.EarlySimulationCall)
	receipts := make(chan *brokercontracts.EarlySimulationReceipt)
	invocation, err := NewAuthenticatedEarlySimulation(proof, EarlySimulationProviderSource{
		SelectCurrent: func(context.Context, contracts.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01EarlySelection, *brokercontracts.UC01AcceptedEarlyScenario, error) {
			selected := currentEarlyScenario(stale)
			return &selected.selected, selected.accepted, nil
		},
		Port: brokercontracts.WorkflowDispatchPort{EarlySimulationCall: calls, EarlySimulationReceipt: receipts},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := invocation.Start(ctx); err != nil {
		t.Fatal(err)
	}
	snapshot, err := invocation.SendUC01EarlyTarget(ctx, requested)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := modelvalue.ToGo[contracts.UC01Outcome](snapshot.Slots["outcome"], nil)
	if err != nil || outcome != contracts.UC01OutcomeBlocked {
		t.Fatalf("stale agreement outcome %q (lifecycle %q), want blocked: %v", outcome, snapshot.State, err)
	}
	select {
	case call := <-calls:
		t.Fatalf("stale agreement reached the gateway: %+v", call)
	default:
	}
}

func TestAuthenticatedEarlySimulationDoesNotClaimStartWhenLaunchEvidenceIsUnavailable(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	proof := earlySimulationProof(t, ctx)
	target := proof.Target()
	selection := currentEarlyScenario(target)
	calls := make(chan *brokercontracts.EarlySimulationCall)
	receipts := make(chan *brokercontracts.EarlySimulationReceipt)
	serverDone := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				serverDone <- ctx.Err()
				return
			case call := <-calls:
				if call == nil {
					serverDone <- nil
					return
				}
				response := &brokercontracts.EarlySimulationReceipt{Exchange: call.Exchange}
				if call.Admission != nil {
					response.Admission = &brokercontracts.EarlySimulationAdmissionReceipt{Admitted: &target}
				} else if call.Launch != nil {
					diagnostic := "native simulator entry was not observed"
					response.Launch = &brokercontracts.EarlySimulationLaunchReceipt{Diagnostic: &diagnostic}
				} else {
					serverDone <- nil
					return
				}
				select {
				case <-ctx.Done():
					serverDone <- ctx.Err()
					return
				case receipts <- response:
				}
			}
		}
	}()
	invocation, err := NewAuthenticatedEarlySimulation(proof, EarlySimulationProviderSource{
		SelectCurrent: func(_ context.Context, caller contracts.AuthenticatedCaller, requested brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01EarlySelection, *brokercontracts.UC01AcceptedEarlyScenario, error) {
			if caller != proof.Dispatch().Caller || requested != target {
				return nil, nil, nil
			}
			return &selection.selected, selection.accepted, nil
		},
		Port: brokercontracts.WorkflowDispatchPort{EarlySimulationCall: calls, EarlySimulationReceipt: receipts},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := invocation.Start(ctx); err != nil {
		t.Fatal(err)
	}
	snapshot, err := invocation.SendUC01EarlyTarget(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.State != "unavailable" || snapshot.Slots["started"] != nil {
		t.Fatalf("unobserved entry was credited as a start: state=%s slots=%+v", snapshot.State, snapshot.Slots)
	}
	cancel()
	if err := <-serverDone; err != context.Canceled {
		t.Fatal(err)
	}
}

type currentEarlyScenarioResult struct {
	selected brokercontracts.UC01EarlySelection
	accepted *brokercontracts.UC01AcceptedEarlyScenario
}

func currentEarlyScenario(target brokercontracts.UC01EarlyTarget) currentEarlyScenarioResult {
	accepted := &brokercontracts.UC01AcceptedEarlyScenario{
		Verified: brokercontracts.UC01VerifiedEarlyScenario{
			Terms: brokercontracts.UC01EarlyScenarioTerms{Request: contractbase.SimulationRequest{ScenarioName: target.ScenarioId}},
		},
	}
	return currentEarlyScenarioResult{
		selected: brokercontracts.UC01EarlySelection{Target: target, Scenario: func() *contractbase.SimulationRequest {
			request := contractbase.SimulationRequest{ScenarioName: target.ScenarioId}
			return &request
		}()},
		accepted: accepted,
	}
}

func earlySimulationProof(t *testing.T, parent context.Context) *engineeradmission.EarlyIntent {
	t.Helper()
	caller := contracts.AuthenticatedCaller{PrincipalId: "engineer-317", ProjectId: "project-317", Role: contracts.CallerRoleEngineer}
	request := contracts.RequestEarlySimulation{
		Revision:   contracts.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-1", Fingerprint: "fingerprint-1"},
		ScenarioId: "UC01Probe::Quick",
	}
	payload, err := json.Marshal(contracts.EarlySimulationEnvelope{Operation: contracts.EarlySimulationOperation, Request: request})
	if err != nil {
		t.Fatal(err)
	}
	verified, done := engineeradmission.WithVerifiedIngress(parent, caller, payload)
	verified = engineeradmission.WithEarlyPeer(verified, func(ctx context.Context, expected contracts.AuthenticatedCaller) bool {
		return ctx.Err() == nil && expected == caller
	})
	t.Cleanup(done)
	proof, err := engineeradmission.ConsumeEarlySimulation(verified, payload, caller.ProjectId, func() (string, error) {
		return "attempt-1", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return proof
}
