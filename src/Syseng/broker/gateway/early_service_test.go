package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	design "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	designcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	engineeradmission "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestEarlySimulationServiceUsesCurrentAgreementAndPreservesObservedStartAfterTerminalLoss(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	caller := api.AuthenticatedCaller{PrincipalId: "engineer-317", ProjectId: "project-317", Role: api.CallerRoleEngineer}
	scope := brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "snapshot-317"}
	modelEntry := "models/uc01.sysml"
	calls := make(chan *brokercontracts.EarlySimulationCall)
	receipts := make(chan *brokercontracts.EarlySimulationReceipt)
	dispatches := make(chan brokercontracts.WorkflowDispatch)
	staged := make(chan *brokercontracts.StagedWorkflowResult)
	designPort := brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: staged, EarlySimulationCall: calls, EarlySimulationReceipt: receipts,
	}
	designPeer := brokercontracts.WorkflowDispatchPortPeer{
		Dispatch: dispatches, Staged: staged, EarlySimulationCall: calls, EarlySimulationReceipt: receipts,
	}
	adapter := modeladapter.Adapter{Scope: scope, EarlySimulationRunner: observedEarlyTestRunner{}}
	service, err := NewEngineerEarlySimulationWithProviders(caller.ProjectId, designPeer, EarlySimulationProviders{
		CurrentAgreement: func(_ context.Context, actual api.AuthenticatedCaller, target brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
			if actual != caller || target.AttemptId == "" || target.ScenarioId == "" {
				return nil, nil
			}
			return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: acceptedEarlyScenario(scope, modelEntry, target)}, nil
		},
		ModelRunner: adapter.Run,
	})
	if err != nil {
		t.Fatal(err)
	}

	request := api.RequestEarlySimulation{
		Revision:   api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-317", Fingerprint: "fingerprint-317"},
		ScenarioId: "UC01Probe::Quick",
	}
	payload, err := json.Marshal(api.EarlySimulationEnvelope{Operation: api.EarlySimulationOperation, Request: request})
	if err != nil {
		t.Fatal(err)
	}
	verified, done := engineeradmission.WithVerifiedIngress(ctx, caller, payload)
	verified = engineeradmission.WithEarlyPeer(verified, func(live context.Context, expected api.AuthenticatedCaller) bool {
		return live.Err() == nil && expected == caller
	})
	t.Cleanup(done)

	ownerDone := make(chan error, 1)
	go func() {
		dispatch := <-dispatches
		proof, err := service.ClaimEarlyIntent(dispatch)
		if err != nil {
			ownerDone <- err
			return
		}
		selectCurrent := func(_ context.Context, actual api.AuthenticatedCaller, target brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01EarlySelection, *brokercontracts.UC01AcceptedEarlyScenario, error) {
			if actual != caller {
				return nil, nil, nil
			}
			accepted := acceptedEarlyScenario(scope, modelEntry, target)
			selection := &brokercontracts.UC01EarlySelection{Target: target, Scenario: &contractbase.SimulationRequest{ScenarioName: target.ScenarioId}}
			return selection, accepted, nil
		}
		invocation, err := design.NewAuthenticatedEarlySimulation(proof, design.EarlySimulationProviderSource{
			SelectCurrent: selectCurrent,
			Port:          designPort,
		})
		if err != nil {
			ownerDone <- err
			return
		}
		if _, err := invocation.Start(ctx); err != nil {
			ownerDone <- err
			return
		}
		target := proof.Target()
		snapshot, err := invocation.SendUC01EarlyTarget(ctx, target)
		if err != nil {
			ownerDone <- err
			return
		}
		outcome, err := modelvalue.ToGo[api.UC01Outcome](snapshot.Slots["outcome"], nil)
		if err != nil {
			ownerDone <- err
			return
		}
		reason, err := modelvalue.ToGo[string](snapshot.Slots["reason"], nil)
		if err != nil {
			ownerDone <- err
			return
		}
		started, err := modelvalue.ToGo[*brokercontracts.UC01EarlyStart](snapshot.Slots["started"], nil)
		if err != nil {
			ownerDone <- err
			return
		}
		evidence, err := modelvalue.ToGo[*designcontracts.UC01SimulationEvidence](snapshot.Slots["earlyEvidence"], nil)
		if err != nil {
			ownerDone <- err
			return
		}
		staged <- &brokercontracts.StagedWorkflowResult{Reply: api.EarlySimulationReply{
			Target: target, Outcome: outcome, Reason: reason, Started: started, EarlyEvidence: evidence,
		}}
		ownerDone <- nil
	}()

	reply, err := service.Dispatch(verified, payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-ownerDone; err != nil {
		t.Fatal(err)
	}
	want := brokercontracts.UC01EarlyTarget{AttemptId: reply.Target.AttemptId, Revision: request.Revision, ScenarioId: request.ScenarioId}
	if reply.Target != want || reply.Outcome != api.UC01OutcomeUnavailable || reply.Started == nil || *reply.Started != (brokercontracts.UC01EarlyStart{Target: want, RunId: "observed-run-317"}) || reply.EarlyEvidence != nil {
		t.Fatalf("typed gateway did not preserve the independently observed start after terminal loss: %+v", reply)
	}
}

func TestEarlySimulationGatewayRechecksAgreementBeforeLaunch(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer-318", ProjectId: "project-318", Role: api.CallerRoleEngineer}
	scope := brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "snapshot-318"}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "attempt-318",
		Revision:   api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-318", Fingerprint: "fingerprint-318"},
		ScenarioId: "UC01Probe::Quick",
	}
	modelEntry := "models/uc01.sysml"
	current := acceptedEarlyScenario(scope, modelEntry, target)
	var modelStarts atomic.Int32
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-318", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
			return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: current}, nil
		},
		ModelRunner: func(ctx context.Context, port brokercontracts.ModelEvidencePort) error {
			modelStarts.Add(1)
			adapter := modeladapter.Adapter{Scope: scope, EarlySimulationRunner: ambiguousEarlyTestRunner{}}
			return adapter.Run(ctx, port)
		},
	})
	defer session.close()
	selection := brokercontracts.UC01EarlySelection{Target: target, Scenario: &contractbase.SimulationRequest{ScenarioName: target.ScenarioId}}
	intent := brokercontracts.UC01EarlyIntent{Target: target, Requester: brokercontracts.UC01ActorEngineer, ExplicitlyRequested: boolPointer(true), AuthenticatedAndAuthorized: boolPointer(true)}
	if receipt := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange:  brokercontracts.EvidenceExchange{InvocationId: "invocation-318", RequestId: "admission-318"},
		Admission: &brokercontracts.EarlySimulationAdmission{Selected: selection, Intent: intent, AtSelection: current},
	}); receipt.Admission == nil || receipt.Admission.Admitted == nil {
		t.Fatalf("current agreement was not admitted: %+v", receipt)
	}
	changed := *current
	changed.Verified.Terms.ExpectedBehaviour = "changed after admission"
	changed.ReviewedScenario.Terms = changed.Verified.Terms
	current = &changed
	call := func(requestID string) *brokercontracts.EarlySimulationCall {
		return &brokercontracts.EarlySimulationCall{
			Exchange: brokercontracts.EvidenceExchange{InvocationId: "invocation-318", RequestId: requestID},
			Launch:   &brokercontracts.EarlySimulationLaunch{Selected: selection, Admitted: target},
		}
	}
	receipt := session.handle(t.Context(), call("launch-318"))
	if receipt.Launch == nil || receipt.Launch.ObservedStart != nil || receipt.Launch.Diagnostic == nil || modelStarts.Load() != 0 {
		t.Fatalf("launch proceeded after the current agreement changed: receipt=%+v model starts=%d", receipt, modelStarts.Load())
	}
}

func TestEarlySimulationGatewayDoesNotRetryAmbiguousLaunchWithFreshExchange(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer-319", ProjectId: "project-319", Role: api.CallerRoleEngineer}
	scope := brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "snapshot-319"}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "attempt-319",
		Revision:   api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-319", Fingerprint: "fingerprint-319"},
		ScenarioId: "UC01Probe::Quick",
	}
	var launches atomic.Int32
	agreement := acceptedEarlyScenario(scope, "models/uc01.sysml", target)
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-319", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
			return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreement}, nil
		},
		ModelRunner: func(ctx context.Context, port brokercontracts.ModelEvidencePort) error {
			adapter := modeladapter.Adapter{Scope: scope, EarlySimulationRunner: countedAmbiguousEarlyTestRunner{calls: &launches}}
			return adapter.Run(ctx, port)
		},
	})
	defer session.close()
	selection := brokercontracts.UC01EarlySelection{Target: target, Scenario: &contractbase.SimulationRequest{ScenarioName: target.ScenarioId}}
	intent := brokercontracts.UC01EarlyIntent{Target: target, Requester: brokercontracts.UC01ActorEngineer, ExplicitlyRequested: boolPointer(true), AuthenticatedAndAuthorized: boolPointer(true)}
	admitted := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange:  brokercontracts.EvidenceExchange{InvocationId: "invocation-319", RequestId: "admission-319"},
		Admission: &brokercontracts.EarlySimulationAdmission{Selected: selection, Intent: intent, AtSelection: agreement},
	})
	if admitted.Admission == nil || admitted.Admission.Admitted == nil {
		t.Fatalf("current agreement was not admitted: %+v", admitted)
	}
	launch := func(requestID string) *brokercontracts.EarlySimulationCall {
		return &brokercontracts.EarlySimulationCall{
			Exchange: brokercontracts.EvidenceExchange{InvocationId: "invocation-319", RequestId: requestID},
			Launch:   &brokercontracts.EarlySimulationLaunch{Selected: selection, Admitted: target},
		}
	}
	first := session.handle(t.Context(), launch("launch-319a"))
	second := session.handle(t.Context(), launch("launch-319b"))
	if first.Launch == nil || first.Launch.ObservedStart != nil || second.Launch == nil || second.Launch.ObservedStart != nil || launches.Load() != 1 {
		t.Fatalf("ambiguous launch was retried or claimed as observed: first=%+v second=%+v runner calls=%d", first, second, launches.Load())
	}
}

func TestEarlySimulationServiceWithoutIndependentRunnerDoesNotClaimStart(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer-320", ProjectId: "project-320", Role: api.CallerRoleEngineer}
	scope := brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "snapshot-320"}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "attempt-320",
		Revision:   api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-320", Fingerprint: "fingerprint-320"},
		ScenarioId: "UC01Probe::Quick",
	}
	modelEntry := "models/uc01.sysml"
	agreement := acceptedEarlyScenario(scope, modelEntry, target)
	adapter := modeladapter.Adapter{Scope: scope}
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-320", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
			return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreement}, nil
		},
		ModelRunner: adapter.Run,
	})
	defer session.close()
	selection := brokercontracts.UC01EarlySelection{Target: target, Scenario: &contractbase.SimulationRequest{ScenarioName: target.ScenarioId}}
	intent := brokercontracts.UC01EarlyIntent{Target: target, Requester: brokercontracts.UC01ActorEngineer, ExplicitlyRequested: boolPointer(true), AuthenticatedAndAuthorized: boolPointer(true)}
	admitted := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange:  brokercontracts.EvidenceExchange{InvocationId: "invocation-320", RequestId: "admission-320"},
		Admission: &brokercontracts.EarlySimulationAdmission{Selected: selection, Intent: intent, AtSelection: agreement},
	})
	if admitted.Admission == nil || admitted.Admission.Admitted == nil {
		t.Fatalf("current agreement was not admitted: %+v", admitted)
	}
	launch := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "invocation-320", RequestId: "launch-320"},
		Launch:   &brokercontracts.EarlySimulationLaunch{Selected: selection, Admitted: target},
	})
	if launch.Launch == nil || launch.Launch.ObservedStart != nil || launch.Launch.Diagnostic == nil || *launch.Launch.Diagnostic == "" {
		t.Fatalf("missing independent runner was reported as an observed start: %+v", launch)
	}
}

type observedEarlyTestRunner struct{}

func (observedEarlyTestRunner) LaunchEarlySimulation(_ context.Context, launch brokercontracts.EarlySimulationRunnerLaunch) (*brokercontracts.EarlySimulationRunnerStart, error) {
	return &brokercontracts.EarlySimulationRunnerStart{
		Model:           launch.ExecutableScenario.Terms.Base,
		Run:             brokercontracts.UC01EarlyStart{Target: launch.Target, RunId: "observed-run-317"},
		ObservedClosure: launch.ExecutableScenario,
	}, nil
}

func (observedEarlyTestRunner) ObserveEarlySimulation(context.Context, brokercontracts.UC01EarlyStart) (*brokercontracts.UC01EarlyTerminal, error) {
	return nil, errors.New("terminal evidence was not observed")
}

type ambiguousEarlyTestRunner struct{}

func (ambiguousEarlyTestRunner) LaunchEarlySimulation(context.Context, brokercontracts.EarlySimulationRunnerLaunch) (*brokercontracts.EarlySimulationRunnerStart, error) {
	return nil, nil
}

func (ambiguousEarlyTestRunner) ObserveEarlySimulation(context.Context, brokercontracts.UC01EarlyStart) (*brokercontracts.UC01EarlyTerminal, error) {
	return nil, errors.New("terminal evidence was not observed")
}

type countedAmbiguousEarlyTestRunner struct{ calls *atomic.Int32 }

func (runner countedAmbiguousEarlyTestRunner) LaunchEarlySimulation(context.Context, brokercontracts.EarlySimulationRunnerLaunch) (*brokercontracts.EarlySimulationRunnerStart, error) {
	runner.calls.Add(1)
	return nil, nil
}

func (countedAmbiguousEarlyTestRunner) ObserveEarlySimulation(context.Context, brokercontracts.UC01EarlyStart) (*brokercontracts.UC01EarlyTerminal, error) {
	return nil, errors.New("terminal evidence was not observed")
}

func acceptedEarlyScenario(scope brokercontracts.EvidenceScope, modelEntry string, target brokercontracts.UC01EarlyTarget) *brokercontracts.UC01AcceptedEarlyScenario {
	terms := brokercontracts.UC01EarlyScenarioTerms{
		Base:    brokercontracts.BoundModelSelection{Scope: scope, ModelEntry: modelEntry},
		Request: contractbase.SimulationRequest{ScenarioName: target.ScenarioId},
	}
	return &brokercontracts.UC01AcceptedEarlyScenario{
		ReviewedScenario: brokercontracts.UC01EarlyScenarioProposal{Terms: terms},
		Verified:         brokercontracts.UC01VerifiedEarlyScenario{Revision: target.Revision, Terms: terms},
	}
}

func boolPointer(value bool) *bool { return &value }
