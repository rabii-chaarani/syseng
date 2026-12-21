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
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestDarwinEngineerReviewEarlyProviderCompositionRetainsStartAfterProtectedTerminalLoss(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	lanes := broker.NewConnections()
	var handlers broker.UnixHandlers
	if err := handlers.EnableEarlySimulation(earlyEngineer.ProjectId, lanes.SysengBrokerGatewayDesign); err != nil {
		t.Fatal(err)
	}
	target := brokercontracts.UC01EarlyTarget{
		AttemptId:  "pending",
		Revision:   api.UC01RevisionBinding{StageName: uc01IngressRequest.Revision.StageName, RevisionKey: uc01IngressRequest.Revision.RevisionKey, Fingerprint: uc01IngressRequest.Revision.Fingerprint},
		ScenarioId: uc01IngressRequest.ScenarioId,
	}
	selected := brokercontracts.UC01EarlySelection{Target: target, Scenario: &api.SimulationRequest{ScenarioName: target.ScenarioId}}
	agreement := &brokercontracts.UC01AcceptedEarlyScenario{
		Verified: brokercontracts.UC01VerifiedEarlyScenario{Terms: brokercontracts.UC01EarlyScenarioTerms{Request: api.SimulationRequest{ScenarioName: target.ScenarioId}}},
	}
	serviceDone := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				serviceDone <- ctx.Err()
				return
			case call := <-lanes.SysengBrokerGatewayDesign.EarlySimulationCall:
				if call == nil {
					serviceDone <- errors.New("Design Control sent an empty early operation")
					return
				}
				response := &brokercontracts.EarlySimulationReceipt{Exchange: call.Exchange}
				switch {
				case call.Admission != nil:
					admitted := call.Admission.Selected.Target
					response.Admission = &brokercontracts.EarlySimulationAdmissionReceipt{Admitted: &admitted}
				case call.Launch != nil:
					response.Launch = &brokercontracts.EarlySimulationLaunchReceipt{ObservedStart: &brokercontracts.UC01EarlyStart{Target: call.Launch.Selected.Target, RunId: "run-1"}}
				case call.TerminalLookup != nil:
					// The protected product path retains this observed start when
					// the terminal observation is absent.
					response.TerminalLookup = &brokercontracts.EarlySimulationTerminalReceipt{}
				default:
					serviceDone <- errors.New("Design Control sent an unknown early operation")
					return
				}
				select {
				case <-ctx.Done():
					serviceDone <- ctx.Err()
					return
				case lanes.SysengBrokerGatewayDesign.EarlySimulationReceipt <- response:
				}
			}
		}
	}()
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
					return &selected, agreement, nil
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
	cancel()
	if err := <-serviceDone; err != context.Canceled {
		t.Fatal(err)
	}
}
