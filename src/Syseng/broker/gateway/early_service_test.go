package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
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
	readCurrent := func(_ context.Context, actual api.AuthenticatedCaller, target brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
		if actual != caller || target.AttemptId == "" || target.ScenarioId == "" {
			return nil, nil
		}
		return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: acceptedEarlyScenario(scope, modelEntry, target)}, nil
	}
	service, err := NewEngineerEarlySimulationWithProviders(caller.ProjectId, designPeer, EarlySimulationProviders{
		CurrentAgreement: readCurrent,
		LaunchFence:      earlyFenceFromRead(readCurrent),
		ModelRunner:      adapter.Run,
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
	readCurrent := func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
		return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: current}, nil
	}
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-318", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: readCurrent,
		LaunchFence:      earlyFenceFromRead(readCurrent),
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
	if receipt.Launch == nil || receipt.Launch.ObservedStart != nil || receipt.Launch.ObservedRefusal == nil || receipt.Launch.ObservedRefusal.Target != target || modelStarts.Load() != 0 {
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
	readCurrent := func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
		return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreement}, nil
	}
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-319", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: readCurrent,
		LaunchFence:      earlyFenceFromRead(readCurrent),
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
	readCurrent := func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
		return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreement}, nil
	}
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-320", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: readCurrent,
		LaunchFence:      earlyFenceFromRead(readCurrent),
		ModelRunner:      adapter.Run,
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

func TestEarlySimulationGatewayRequiresProtectedLaunchFenceAndUsesGatewayExchange(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer-321", ProjectId: "project-321", Role: api.CallerRoleEngineer}
	scope := brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "snapshot-321"}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "attempt-321",
		Revision:   api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-321", Fingerprint: "fingerprint-321"},
		ScenarioId: "UC01Probe::Quick",
	}
	agreement := acceptedEarlyScenario(scope, "models/uc01.sysml", target)
	var fenceCalls atomic.Int32
	var runnerLaunches atomic.Int32
	var providerExchange brokercontracts.EvidenceExchange
	providers := EarlySimulationProviders{
		CurrentAgreement: func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
			return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreement}, nil
		},
		LaunchFence: func(ctx context.Context, dispatch brokercontracts.WorkflowDispatch, selected brokercontracts.UC01EarlyTarget, expected brokercontracts.UC01AcceptedEarlyScenario, use func(context.Context, *brokercontracts.UC01ScenarioAgreementRecord) error) error {
			fenceCalls.Add(1)
			if dispatch.InvocationId != "invocation-321" || selected != target || expected.Verified.Terms != agreement.Verified.Terms {
				return errors.New("early launch fence rejected the expected current agreement")
			}
			return use(ctx, &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreement})
		},
		ModelRunner: func(ctx context.Context, port brokercontracts.ModelEvidencePort) error {
			for call := range port.Request {
				providerExchange = *call.Exchange
				runnerLaunches.Add(1)
				launch := call.EarlySimulationLaunch
				start := &brokercontracts.EarlySimulationRunnerStart{
					Model:           launch.ExecutableScenario.Terms.Base,
					Run:             brokercontracts.UC01EarlyStart{Target: launch.Target, RunId: "observed-run-321"},
					ObservedClosure: launch.ExecutableScenario,
				}
				port.Result <- brokercontracts.ModelEvidenceResult{Scope: call.Scope, Exchange: call.Exchange, EarlySimulationStart: start}
			}
			return nil
		},
	}
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-321", Caller: caller}, target, caller.ProjectId, providers)
	defer session.close()
	selection := brokercontracts.UC01EarlySelection{Target: target, Scenario: &contractbase.SimulationRequest{ScenarioName: target.ScenarioId}}
	intent := brokercontracts.UC01EarlyIntent{Target: target, Requester: brokercontracts.UC01ActorEngineer, ExplicitlyRequested: boolPointer(true), AuthenticatedAndAuthorized: boolPointer(true)}
	admitted := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange:  brokercontracts.EvidenceExchange{InvocationId: "invocation-321", RequestId: "owner-admission-321"},
		Admission: &brokercontracts.EarlySimulationAdmission{Selected: selection, Intent: intent, AtSelection: agreement},
	})
	if admitted.Admission == nil || admitted.Admission.Admitted == nil {
		t.Fatalf("current agreement was not admitted: %+v", admitted)
	}
	ownerExchange := brokercontracts.EvidenceExchange{InvocationId: "invocation-321", RequestId: "owner-launch-321"}
	launched := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange: ownerExchange,
		Launch:   &brokercontracts.EarlySimulationLaunch{Selected: selection, Admitted: target},
	})
	if launched.Launch == nil || launched.Launch.ObservedStart == nil || fenceCalls.Load() != 1 || runnerLaunches.Load() != 1 {
		t.Fatalf("protected launch did not use one fenced runner effect: receipt=%+v fences=%d runner calls=%d", launched, fenceCalls.Load(), runnerLaunches.Load())
	}
	if providerExchange == ownerExchange || providerExchange.InvocationId == "" || providerExchange.RequestId == "" {
		t.Fatalf("ModelAdapter did not receive a separate gateway-owned exchange: owner=%+v provider=%+v", ownerExchange, providerExchange)
	}
	observedRun := *launched.Launch.ObservedStart
	launched.Launch.ObservedStart.RunId = "mutated-by-receipt-consumer"
	if session.run == nil || *session.run != observedRun {
		t.Fatalf("projected start receipt aliases gateway-owned run state: receipt=%+v retained=%+v", launched.Launch.ObservedStart, session.run)
	}
}

func TestEarlySimulationGatewayRefusesUnfencedLaunch(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer-322", ProjectId: "project-322", Role: api.CallerRoleEngineer}
	scope := brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "snapshot-322"}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "attempt-322",
		Revision:   api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-322", Fingerprint: "fingerprint-322"},
		ScenarioId: "UC01Probe::Quick",
	}
	agreement := acceptedEarlyScenario(scope, "models/uc01.sysml", target)
	var runnerCalls atomic.Int32
	session := newEarlySimulationGatewaySession(brokercontracts.WorkflowDispatch{InvocationId: "invocation-322", Caller: caller}, target, caller.ProjectId, EarlySimulationProviders{
		CurrentAgreement: func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
			return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreement}, nil
		},
		ModelRunner: func(context.Context, brokercontracts.ModelEvidencePort) error {
			runnerCalls.Add(1)
			return errors.New("runner must not be reached without the protected fence")
		},
	})
	defer session.close()
	selection := brokercontracts.UC01EarlySelection{Target: target, Scenario: &contractbase.SimulationRequest{ScenarioName: target.ScenarioId}}
	intent := brokercontracts.UC01EarlyIntent{Target: target, Requester: brokercontracts.UC01ActorEngineer, ExplicitlyRequested: boolPointer(true), AuthenticatedAndAuthorized: boolPointer(true)}
	admitted := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange:  brokercontracts.EvidenceExchange{InvocationId: "invocation-322", RequestId: "owner-admission-322"},
		Admission: &brokercontracts.EarlySimulationAdmission{Selected: selection, Intent: intent, AtSelection: agreement},
	})
	if admitted.Admission == nil || admitted.Admission.Admitted == nil {
		t.Fatalf("current agreement was not admitted: %+v", admitted)
	}
	launch := session.handle(t.Context(), &brokercontracts.EarlySimulationCall{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: "invocation-322", RequestId: "owner-launch-322"},
		Launch:   &brokercontracts.EarlySimulationLaunch{Selected: selection, Admitted: target},
	})
	if launch.Launch == nil || launch.Launch.ObservedStart != nil || launch.Launch.Diagnostic == nil || runnerCalls.Load() != 0 {
		t.Fatalf("unfenced launch crossed into ModelAdapter: receipt=%+v runner calls=%d", launch, runnerCalls.Load())
	}
}

func TestEarlySimulationModelAdapterRefusesRetryAfterAmbiguousLaunch(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer-323", ProjectId: "project-323", Role: api.CallerRoleEngineer}
	scope := brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "snapshot-323"}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "attempt-323",
		Revision:   api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "revision-323", Fingerprint: "fingerprint-323"},
		ScenarioId: "UC01Probe::Quick",
	}
	agreement := acceptedEarlyScenario(scope, "models/uc01.sysml", target).Verified
	var launches atomic.Int32
	adapter := modeladapter.Adapter{Scope: scope, EarlySimulationRunner: countedAmbiguousEarlyTestRunner{calls: &launches}}
	requests := make(chan brokercontracts.ModelEvidenceCall)
	results := make(chan brokercontracts.ModelEvidenceResult)
	done := make(chan error, 1)
	go func() {
		done <- adapter.Run(t.Context(), brokercontracts.ModelEvidencePort{Request: requests, Result: results})
	}()
	for _, requestID := range []string{"gateway-launch-first", "gateway-launch-retry"} {
		exchange := brokercontracts.EvidenceExchange{InvocationId: "invocation-323", RequestId: requestID}
		launch := brokercontracts.EarlySimulationRunnerLaunch{Target: target, AgreedScenario: agreement.Terms.Request, ExecutableScenario: &agreement}
		requests <- brokercontracts.ModelEvidenceCall{
			Scope: scope, ModelEntry: agreement.Terms.Base.ModelEntry, Operation: brokercontracts.ModelEvidenceOperationLaunchEarlySimulation,
			Exchange: &exchange, EarlySimulationLaunch: &launch,
		}
		result := <-results
		if result.EarlySimulationStart != nil {
			t.Fatalf("ambiguous runner response was claimed as a start: %+v", result)
		}
	}
	close(requests)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if launches.Load() != 1 {
		t.Fatalf("ModelAdapter repeated an ambiguous early launch: runner calls=%d", launches.Load())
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

func earlyFenceFromRead(read func(context.Context, api.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error)) EarlySimulationLaunchFence {
	return func(ctx context.Context, dispatch brokercontracts.WorkflowDispatch, target brokercontracts.UC01EarlyTarget, expected brokercontracts.UC01AcceptedEarlyScenario, use func(context.Context, *brokercontracts.UC01ScenarioAgreementRecord) error) error {
		current, err := read(ctx, dispatch.Caller, target)
		if err != nil {
			return err
		}
		if current == nil || current.RetiredBy != nil || current.Accepted == nil ||
			!earlyValueEqual(reflect.ValueOf(current.Accepted), reflect.ValueOf(&expected)) {
			return &EarlySimulationLaunchDenied{Reason: "test fence did not verify the current agreement"}
		}
		return use(ctx, current)
	}
}
