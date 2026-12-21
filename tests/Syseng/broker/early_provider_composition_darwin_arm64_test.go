package broker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	design "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	designcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestDarwinEngineerReviewEarlyProviderCompositionRetainsStartAfterProtectedTerminalLoss(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	lanes := broker.NewConnections()
	scope := brokercontracts.EvidenceScope{ProjectId: earlyEngineer.ProjectId, SnapshotId: "snapshot-317"}
	modelEntry := "models/uc01.sysml"
	var handlers broker.UnixHandlers
	if err := handlers.EnableEarlySimulationWithProviders(earlyEngineer.ProjectId, lanes.SysengBrokerGatewayDesign, gateway.EarlySimulationProviders{
		CurrentAgreement: func(_ context.Context, caller api.AuthenticatedCaller, requested brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error) {
			if caller != earlyEngineer || requested != targetForEarlyTest(requested, uc01IngressRequest) {
				return nil, nil
			}
			return &brokercontracts.UC01ScenarioAgreementRecord{Accepted: agreementForEarlyTest(scope, modelEntry, requested)}, nil
		},
		LaunchFence: func(fenceCtx context.Context, dispatch brokercontracts.WorkflowDispatch, requested brokercontracts.UC01EarlyTarget, expected brokercontracts.UC01AcceptedEarlyScenario, use func(context.Context, *brokercontracts.UC01ScenarioAgreementRecord) error) error {
			current := agreementForEarlyTest(scope, modelEntry, requested)
			if dispatch.Caller != earlyEngineer || requested != targetForEarlyTest(requested, uc01IngressRequest) || expected.Verified.Terms != current.Verified.Terms {
				return &gateway.EarlySimulationLaunchDenied{Reason: "test owner or Records agreement is stale"}
			}
			return use(fenceCtx, &brokercontracts.UC01ScenarioAgreementRecord{Accepted: current})
		},
		ModelRunner: func(modelCtx context.Context, port brokercontracts.ModelEvidencePort) error {
			adapter := modeladapter.Adapter{Scope: scope, EarlySimulationRunner: darwinEarlySimulationRunner{}}
			return adapter.Run(modelCtx, port)
		},
	}); err != nil {
		t.Fatal(err)
	}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "pending",
		Revision:   api.UC01RevisionBinding{StageName: uc01IngressRequest.Revision.StageName, RevisionKey: uc01IngressRequest.Revision.RevisionKey, Fingerprint: uc01IngressRequest.Revision.Fingerprint},
		ScenarioId: uc01IngressRequest.ScenarioId,
	}
	selected := brokercontracts.UC01EarlySelection{Target: target, Scenario: &api.SimulationRequest{ScenarioName: target.ScenarioId}}
	ownerDone := make(chan error, 1)
	go func() {
		select {
		case <-ctx.Done():
			ownerDone <- ctx.Err()
			return
		case dispatch := <-lanes.SysengBrokerDesignControlWork.Dispatch:
			target.AttemptId = dispatch.InvocationId
			selected.Target = target
			invocation, err := handlers.NewEarlySimulationOccurrenceWithSource(dispatch, design.EarlySimulationProviderSource{
				SelectCurrent: func(_ context.Context, caller api.AuthenticatedCaller, requested brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01EarlySelection, *brokercontracts.UC01AcceptedEarlyScenario, error) {
					if caller != earlyEngineer || requested != target {
						return nil, nil, nil
					}
					return &selected, agreementForEarlyTest(scope, modelEntry, requested), nil
				},
				Port: lanes.SysengBrokerDesignControlWork,
			})
			if err != nil {
				ownerDone <- err
				return
			}
			if _, err := invocation.Start(ctx); err != nil {
				ownerDone <- err
				return
			}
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
			select {
			case <-ctx.Done():
				ownerDone <- ctx.Err()
			case lanes.SysengBrokerDesignControlWork.Staged <- &brokercontracts.StagedWorkflowResult{Reply: api.EarlySimulationReply{
				Target: target, Outcome: outcome, Reason: reason, Started: started, EarlyEvidence: evidence,
			}}:
				ownerDone <- nil
			}
		}
	}()

	profile := &earlyProfile{}
	reply := runEarlyProfile(t, ctx, handlers, profile, "")
	if err := <-ownerDone; err != nil {
		t.Fatal(err)
	}
	if profile.checks.Load() != 2 {
		t.Fatalf("protected engineer connection was not rechecked: %d checks", profile.checks.Load())
	}
	want := brokercontracts.UC01EarlyTarget{AttemptId: target.AttemptId, Revision: uc01IngressRequest.Revision, ScenarioId: uc01IngressRequest.ScenarioId}
	if reply.Target != want || reply.Outcome != api.UC01OutcomeUnavailable || reply.Started == nil || *reply.Started != (brokercontracts.UC01EarlyStart{Target: want, RunId: "run-1"}) || reply.EarlyEvidence != nil {
		t.Fatalf("protected early simulation did not preserve the verified start across terminal loss: %+v", reply)
	}
}

func agreementForEarlyTest(scope brokercontracts.EvidenceScope, modelEntry string, target brokercontracts.UC01EarlyTarget) *brokercontracts.UC01AcceptedEarlyScenario {
	terms := brokercontracts.UC01EarlyScenarioTerms{
		Base:    brokercontracts.BoundModelSelection{Scope: scope, ModelEntry: modelEntry},
		Request: api.SimulationRequest{ScenarioName: target.ScenarioId},
	}
	return &brokercontracts.UC01AcceptedEarlyScenario{
		ReviewedScenario: brokercontracts.UC01EarlyScenarioProposal{Terms: terms},
		Verified:         brokercontracts.UC01VerifiedEarlyScenario{Revision: target.Revision, Terms: terms},
	}
}

func targetForEarlyTest(requested brokercontracts.UC01EarlyTarget, request api.RequestEarlySimulation) brokercontracts.UC01EarlyTarget {
	return brokercontracts.UC01EarlyTarget{AttemptId: requested.AttemptId, Revision: request.Revision, ScenarioId: request.ScenarioId}
}

type darwinEarlySimulationRunner struct{}

func (darwinEarlySimulationRunner) LaunchEarlySimulation(_ context.Context, launch brokercontracts.EarlySimulationRunnerLaunch) (*brokercontracts.EarlySimulationRunnerStart, error) {
	return &brokercontracts.EarlySimulationRunnerStart{
		Model:           launch.ExecutableScenario.Terms.Base,
		Run:             brokercontracts.UC01EarlyStart{Target: launch.Target, RunId: "run-1"},
		ObservedClosure: launch.ExecutableScenario,
	}, nil
}

func (darwinEarlySimulationRunner) ObserveEarlySimulation(context.Context, brokercontracts.UC01EarlyStart) (*brokercontracts.UC01EarlyTerminal, error) {
	return nil, errors.New("terminal evidence was not observed")
}
