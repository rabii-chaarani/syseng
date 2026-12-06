package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	design "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestEngineerUC01IngressComposedCLI(t *testing.T) {
	caller := contracts.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	request := uc01IngressRequest
	args := []string{"simulate-early", "--stage", request.Revision.StageName, "--revision", request.Revision.RevisionKey,
		"--fingerprint", request.Revision.Fingerprint, "--scenario", request.ScenarioId}
	connections := broker.NewConnections()
	connectionsDesign := connections.SysengBrokerDesignControlWork
	legacy := broker.NewEngineerUC06WorkflowHandler(func(context.Context, json.RawMessage) (contracts.InvestigationReply, error) {
		return contracts.InvestigationReply{}, nil
	})
	handlers := broker.UnixHandlers{EngineerWorkflow: legacy}
	disabled, ctx, identities := startUC01IngressSocket(t, handlers)
	identities <- identityResult{caller: caller}
	var output bytes.Buffer
	if err := engineercli.RunUnixEarlySimulation(ctx, args, disabled, &output); err == nil || output.Len() != 0 {
		t.Fatalf("disabled composed CLI did not refuse the operation: error=%v output=%s", err, output.String())
	}
	if err := handlers.EnableEarlySimulation(caller.ProjectId, connections.SysengBrokerGatewayDesign); err != nil {
		t.Fatal(err)
	}
	socket, ctx, identities := startUC01IngressSocket(t, handlers)
	seen := make(chan brokercontracts.WorkflowDispatch, 1)
	ownerError := make(chan error, 1)
	go func() {
		select {
		case <-ctx.Done():
		case dispatch := <-connectionsDesign.Dispatch:
			seen <- dispatch
			reply, err := exerciseControlledUC01Occurrence(ctx, dispatch)
			ownerError <- err
			select {
			case <-ctx.Done():
			case connectionsDesign.Staged <- &brokercontracts.StagedWorkflowResult{Reply: reply}:
			}
		}
	}()
	identities <- identityResult{caller: caller}
	if err := engineercli.RunUnixEarlySimulation(ctx, args, socket, &output); err != nil {
		t.Fatal(err)
	}
	if err := <-ownerError; err != nil {
		t.Fatal(err)
	}
	dispatch := <-seen
	var reply contracts.EarlySimulationReply
	if err := json.Unmarshal(output.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if dispatch.Request != request || dispatch.Caller != caller || dispatch.InvocationId == "" ||
		reply.Target.AttemptId != dispatch.InvocationId || reply.Outcome != contracts.UC01OutcomeUnavailable ||
		reply.Reason != "a current design revision or unique agreed scenario is unavailable" || reply.Started != nil || reply.EarlyEvidence != nil {
		t.Fatalf("composed CLI and generated occurrence disagreed: dispatch=%+v reply=%+v", dispatch, reply)
	}
}

func exerciseControlledUC01Occurrence(ctx context.Context, dispatch brokercontracts.WorkflowDispatch) (contracts.EarlySimulationReply, error) {
	request, ok := dispatch.Request.(contracts.RequestEarlySimulation)
	if !ok {
		return contracts.EarlySimulationReply{}, errors.New("the Design Control port did not receive a typed simulation request")
	}
	target := brokercontracts.UC01EarlyTarget{AttemptId: dispatch.InvocationId, Revision: request.Revision, ScenarioId: request.ScenarioId}
	intentSite, intent := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProvider(
		func(_ context.Context, input design.SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderInput) (design.SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderOutput, error) {
			permitted := true
			return design.SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderOutput{
				Intent: &brokercontracts.UC01EarlyIntent{Target: input.Target, Requester: brokercontracts.UC01ActorEngineer,
					ExplicitlyRequested: &permitted, AuthenticatedAndAuthorized: &permitted},
			}, nil
		})
	selectionSite, selection := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProvider(
		func(context.Context, design.SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderInput) (design.SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderOutput, error) {
			return design.SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderOutput{}, nil
		})
	admissionSite, _ := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationAdmitExecutionProvider(nil)
	launchSite, _ := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationLaunchScenarioProvider(nil)
	terminalSite, _ := design.BindSysengUC01EarlySimulationRunRequestedEarlySimulationObserveTerminalProvider(nil)
	providers := modelruntime.Providers{intentSite: intent, selectionSite: selection}
	for _, site := range []string{admissionSite, launchSite, terminalSite} {
		providers[site] = func(context.Context, modelvalue.Slots) (modelvalue.Slots, error) {
			return nil, errors.New("unavailable selection drove an unexpected simulator interaction")
		}
	}
	value, err := modelvalue.FromGo(target)
	if err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	owner, err := design.NewEarlySimulationInvocation(modelvalue.Slots{"target": value}, providers)
	if err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	if _, err := owner.Start(ctx); err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	snapshot, err := owner.SendUC01EarlyTarget(ctx, target)
	if err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	outcome, err := modelvalue.ToGo[contracts.UC01Outcome](snapshot.Slots["outcome"], nil)
	if err != nil {
		return contracts.EarlySimulationReply{}, err
	}
	reason, err := modelvalue.ToGo[string](snapshot.Slots["reason"], nil)
	return contracts.EarlySimulationReply{Target: target, Outcome: outcome, Reason: reason}, err
}
