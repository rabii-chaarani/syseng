package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEngineerUC01IngressDrainsCanceledReplyBeforeFreshDispatch(t *testing.T) {
	t.Run("disconnect", func(t *testing.T) { checkUC01LateReplyRecovery(t, false) })
	t.Run("client timeout", func(t *testing.T) { checkUC01LateReplyRecovery(t, true) })
}

func checkUC01LateReplyRecovery(t *testing.T, timeout bool) {
	t.Helper()
	caller := contracts.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	dispatches := make(chan brokercontracts.WorkflowDispatch)
	results := make(chan *brokercontracts.StagedWorkflowResult)
	first := make(chan brokercontracts.WorkflowDispatch, 1)
	closed := make(chan struct{}, 2)
	release := make(chan struct{})
	handlers := broker.UnixHandlers{}
	if err := handlers.EnableEarlySimulation(caller.ProjectId, brokercontracts.WorkflowDispatchPortPeer{Dispatch: dispatches, Staged: results}); err != nil {
		t.Fatal(err)
	}
	handle := handlers.EngineerWorkflow
	handlers.EngineerWorkflow = func(ctx context.Context, who contracts.AuthenticatedCaller, wire json.RawMessage) (json.RawMessage, error) {
		defer func() { closed <- struct{}{} }()
		return handle(ctx, who, wire)
	}
	socket, server, identities := startUC01IngressSocket(t, handlers)
	go func() {
		select {
		case <-server.Done():
			return
		case dispatch := <-dispatches:
			first <- dispatch
			select {
			case <-server.Done():
				return
			case <-release:
			}
			select {
			case <-server.Done():
				return
			case results <- uc01RecoveryReply(dispatch.InvocationId):
			}
		}
		select {
		case <-server.Done():
		case dispatch := <-dispatches:
			select {
			case <-server.Done():
			case results <- uc01RecoveryReply(dispatch.InvocationId):
			}
		}
	}()

	payload := json.RawMessage(`{"operation":"simulate-early","request":{"revision":{"stageName":"behaviour","revisionKey":"r1","fingerprint":"4d75c4f28d6e5de9edb06931743f88c7020a0ca72a3b09571a600cde362e0f2e"},"scenarioId":"UC01ProbeEntry::Quick"}}`)
	identities <- identityResult{caller: caller}
	var finish func()
	if timeout {
		clientContext, cancel := context.WithTimeout(server, 750*time.Millisecond)
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := broker.RequestUnixEarlySimulation(clientContext, socket, uc01IngressRequest)
			done <- err
		}()
		finish = func() {
			if err := <-done; !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "outcome is unknown") {
				t.Fatalf("client did not report the deadline: %v", err)
			}
		}
	} else {
		client, err := net.Dial("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		if err := json.NewEncoder(client).Encode(ipcRequest{Channel: ipcEngineerWorkflow, Payload: payload}); err != nil {
			t.Fatal(err)
		}
		finish = func() {
			if err := client.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
	var original brokercontracts.WorkflowDispatch
	select {
	case original = <-first:
	case <-server.Done():
		t.Fatal("first invocation never reached Design Control")
	}
	finish()
	select {
	case <-closed:
	case <-server.Done():
		t.Fatal("disconnected request was not retired")
	}
	close(release)

	fresh, cancel := context.WithTimeout(server, 2*time.Second)
	defer cancel()
	identities <- identityResult{caller: caller}
	reply := exchangeIPC(t, fresh, socket, ipcEngineerWorkflow, payload)
	if reply.Error != "" {
		t.Fatalf("fresh authorized request was refused: %s", reply.Error)
	}
	if next := requireUC01Unavailable(t, reply.Payload); next.Target.AttemptId == "" || next.Target.AttemptId == original.InvocationId {
		t.Fatalf("fresh request did not receive a distinct invocation: %+v", next)
	}
}

func uc01RecoveryReply(id string) *brokercontracts.StagedWorkflowResult {
	return &brokercontracts.StagedWorkflowResult{Reply: contracts.EarlySimulationReply{
		Outcome: contracts.UC01OutcomeUnavailable,
		Reason:  uc01UnavailableReason,
		Target:  brokercontracts.UC01EarlyTarget{AttemptId: id, Revision: uc01IngressRequest.Revision, ScenarioId: uc01IngressRequest.ScenarioId},
	}}
}

func TestEngineerUC01IngressReportsUnknownAfterReplyLoss(t *testing.T) {
	handled := make(chan struct{}, 2)
	handlers := broker.UnixHandlers{
		EngineerWorkflow: func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
			handled <- struct{}{}
			return nil, errors.New("controlled reply loss")
		},
	}
	socket, ctx, identities := startUC01IngressSocket(t, handlers)
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	_, err := broker.RequestUnixEarlySimulation(stopped, socket, uc01IngressRequest)
	if !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "outcome is unknown") || len(handled) != 0 {
		t.Fatalf("pre-connect cancellation reported an uncertain submission: error=%v dispatches=%d", err, len(handled))
	}
	agent := contracts.AuthenticatedCaller{PrincipalId: "agent", ProjectId: "project-a", Role: contracts.CallerRoleAgent}
	identities <- identityResult{caller: agent}
	_, err = broker.RequestUnixEarlySimulation(ctx, socket, uc01IngressRequest)
	if err == nil || !strings.Contains(err.Error(), "ingress refused") || len(handled) != 0 {
		t.Fatalf("peer refusal was not conclusive: error=%v dispatches=%d", err, len(handled))
	}
	engineer := agent
	engineer.Role = contracts.CallerRoleEngineer
	identities <- identityResult{caller: engineer}
	_, err = broker.RequestUnixEarlySimulation(ctx, socket, uc01IngressRequest)
	if err == nil || !strings.Contains(err.Error(), "outcome is unknown") || len(handled) != 1 {
		t.Fatalf("reply loss did not preserve a single uncertain submission: error=%v dispatches=%d", err, len(handled))
	}
}
