//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestDarwinEngineerUC06AdmissionDispatchesTypedInvestigation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	connections := broker.NewConnections()
	admission := operationgateway.NewEngineerUC06Admission(connections.SysengBrokerGatewayEvidence)
	ownerDispatches := make(chan brokercontracts.WorkflowDispatch, 8)
	var ownerDispatchCount atomic.Int32
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case dispatch := <-connections.SysengBrokerCodeEvidenceWork.Dispatch:
				ownerDispatchCount.Add(1)
				ownerDispatches <- dispatch
				clarification := "select the changed feature before investigating"
				effects := modelvalue.List[brokercontracts.StagedEffect](nil)
				if request, ok := dispatch.Request.(contracts.InvestigateFeature); ok && len(request.Symptoms) > 0 && request.Symptoms[0] == "effect" {
					effects = modelvalue.List[brokercontracts.StagedEffect]{{EffectId: "effect-1", Kind: brokercontracts.EffectKindPublishReply, Target: "caller"}}
				}
				select {
				case connections.SysengBrokerCodeEvidenceWork.Staged <- &brokercontracts.StagedWorkflowResult{
					Reply: contracts.InvestigationReply{Clarification: &clarification}, Effects: effects,
				}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	makePayload := func(symptom string) json.RawMessage {
		t.Helper()
		payload, err := json.Marshal(contracts.InvestigateFeature{
			Model:    contracts.ModelSelection{SnapshotKey: "model-rev-17", ModelEntry: "model/system_model.sysml"},
			Symptoms: modelvalue.List[string]{symptom},
		})
		if err != nil {
			t.Fatal(err)
		}
		return payload
	}

	firstPayload := makePayload("the workflow loses its selected tests")
	reusePayload := makePayload("reuse")
	expiredPayload := makePayload("expire")
	effectPayload := makePayload("effect")
	substitutePayload := makePayload("substitute")
	projectPayload := makePayload("project")
	selectedFeature := "SysengCodeEvidence::investigateFeatureWorkflow"
	selectedPayload, err := json.Marshal(contracts.InvestigateFeature{
		Model:     contracts.ModelSelection{SnapshotKey: "model-rev-17", ModelEntry: "model/system_model.sysml"},
		Selection: &selectedFeature,
		Symptoms:  modelvalue.List[string]{"the workflow loses its selected tests"},
	})
	if err != nil {
		t.Fatal(err)
	}
	otherOperation, err := json.Marshal(contracts.ExerciseScenario{ModelKey: "model-rev-17", ScenarioKey: "scenario-1"})
	if err != nil {
		t.Fatal(err)
	}
	forgedProject := json.RawMessage(`{"projectId":"project-b"}`)

	type retainedRequest struct {
		ctx     context.Context
		payload json.RawMessage
	}
	retained := make(chan retainedRequest, 8)
	replayResult := make(chan error, 1)
	identities := make(chan identityResult, 1)
	admit := func(handlerCtx context.Context, payload json.RawMessage) (contracts.InvestigationReply, error) {
		retained <- retainedRequest{ctx: handlerCtx, payload: bytes.Clone(payload)}
		switch {
		case bytes.Equal(payload, reusePayload):
			reply, err := admission.AdmitEngineerInvestigation(handlerCtx, payload)
			if err != nil {
				return contracts.InvestigationReply{}, err
			}
			_, err = admission.AdmitEngineerInvestigation(handlerCtx, payload)
			replayResult <- err
			return reply, nil
		case bytes.Equal(payload, expiredPayload):
			return contracts.InvestigationReply{}, nil
		case bytes.Equal(payload, substitutePayload):
			return admission.AdmitEngineerInvestigation(handlerCtx, otherOperation)
		case bytes.Equal(payload, projectPayload):
			return admission.AdmitEngineerInvestigation(handlerCtx, forgedProject)
		default:
			return admission.AdmitEngineerInvestigation(handlerCtx, payload)
		}
	}
	serverPath := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{
		EngineerWorkflow: broker.NewEngineerUC06WorkflowHandler(admit),
	})
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}

	identities <- identityResult{caller: engineer}
	firstReply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, firstPayload)
	if firstReply.Error != "" {
		t.Fatalf("valid UC06 request was refused: %s", firstReply.Error)
	}
	var investigation contracts.InvestigationReply
	if err := json.Unmarshal(firstReply.Payload, &investigation); err != nil {
		t.Fatalf("decode UC06 reply: %v", err)
	}
	if investigation.Clarification == nil || *investigation.Clarification != "select the changed feature before investigating" {
		t.Fatalf("unexpected UC06 reply: %#v", investigation)
	}
	_ = <-retained
	firstDispatch := receiveEngineerDispatch(t, ctx, ownerDispatches)
	assertEngineerDispatch(t, firstDispatch, engineer, contracts.InvestigateFeature{
		Model:    contracts.ModelSelection{SnapshotKey: "model-rev-17", ModelEntry: "model/system_model.sysml"},
		Symptoms: modelvalue.List[string]{"the workflow loses its selected tests"},
	})

	identities <- identityResult{caller: engineer}
	if reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, reusePayload); reply.Error != "" {
		t.Fatalf("second valid UC06 request was refused: %s", reply.Error)
	}
	_ = <-retained
	secondDispatch := receiveEngineerDispatch(t, ctx, ownerDispatches)
	if firstDispatch.InvocationId == secondDispatch.InvocationId {
		t.Fatalf("invocation ID was reused: %q", firstDispatch.InvocationId)
	}
	if err := <-replayResult; err == nil {
		t.Fatal("gateway admitted the same handler witness twice")
	}
	t.Run("unexpected staged effects are refused", func(t *testing.T) {
		identities <- identityResult{caller: engineer}
		before := ownerDispatchCount.Load()
		reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, effectPayload)
		if reply.Error == "" {
			t.Fatal("gateway returned a reply after Code Evidence proposed an effect")
		}
		if got := ownerDispatchCount.Load(); got != before+1 {
			t.Fatalf("effect scenario dispatch count %d -> %d, want exactly one owner call", before, got)
		}
		_ = receiveEngineerDispatch(t, ctx, ownerDispatches)
	})

	identities <- identityResult{caller: engineer}
	if reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, expiredPayload); reply.Error != "" {
		t.Fatalf("request with an unused witness was refused: %s", reply.Error)
	}
	expired := <-retained
	before := ownerDispatchCount.Load()
	if _, err := admission.AdmitEngineerInvestigation(expired.ctx, expired.payload); err == nil {
		t.Fatal("gateway admitted a witness after its handler request ended")
	}
	if got := ownerDispatchCount.Load(); got != before {
		t.Fatalf("expired witness reached the owner: dispatch count %d -> %d", before, got)
	}
	t.Run("selected call waits for bound model evidence", func(t *testing.T) {
		identities <- identityResult{caller: engineer}
		before := ownerDispatchCount.Load()
		reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, selectedPayload)
		if reply.Error == "" {
			t.Fatal("selected call was dispatched without bound model evidence")
		}
		if got := ownerDispatchCount.Load(); got != before {
			t.Fatalf("unbound selected call reached the owner: dispatch count %d -> %d", before, got)
		}
	})
	for _, tc := range []struct {
		name    string
		payload json.RawMessage
	}{
		{name: "different operation cannot be substituted", payload: substitutePayload},
		{name: "different project cannot be substituted", payload: projectPayload},
	} {
		t.Run(tc.name, func(t *testing.T) {
			identities <- identityResult{caller: engineer}
			before := ownerDispatchCount.Load()
			reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, tc.payload)
			if reply.Error == "" {
				t.Fatal("gateway admitted substituted payload bytes")
			}
			if got := ownerDispatchCount.Load(); got != before {
				t.Fatalf("substituted request reached the owner: dispatch count %d -> %d", before, got)
			}
		})
	}

	t.Run("wire payload for another catalogued operation is refused", func(t *testing.T) {
		identities <- identityResult{caller: engineer}
		before := ownerDispatchCount.Load()
		reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, otherOperation)
		if reply.Error == "" {
			t.Fatal("non-UC06 operation was decoded as an investigation")
		}
		if got := ownerDispatchCount.Load(); got != before {
			t.Fatalf("non-UC06 operation reached the owner: dispatch count %d -> %d", before, got)
		}
	})

	for _, tc := range []struct {
		name    string
		caller  contracts.AuthenticatedCaller
		channel string
		err     error
	}{
		{name: "wrong role", caller: contracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-a", Role: contracts.CallerRoleAgent}, channel: ipcEngineerWorkflow},
		{name: "wrong channel", caller: engineer, channel: ipcEngineerReview},
		{name: "missing principal", caller: contracts.AuthenticatedCaller{ProjectId: "project-a", Role: contracts.CallerRoleEngineer}, channel: ipcEngineerWorkflow},
		{name: "missing project", caller: contracts.AuthenticatedCaller{PrincipalId: "engineer-1", Role: contracts.CallerRoleEngineer}, channel: ipcEngineerWorkflow},
		{name: "unavailable identity", channel: ipcEngineerWorkflow, err: errors.New("peer identity unavailable")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			identities <- identityResult{caller: tc.caller, err: tc.err}
			before := ownerDispatchCount.Load()
			reply := exchangeIPC(t, ctx, serverPath, tc.channel, firstPayload)
			if reply.Error == "" {
				t.Fatal("unauthorized or unbound request was not refused")
			}
			if got := ownerDispatchCount.Load(); got != before {
				t.Fatalf("unauthorized request reached the owner: dispatch count %d -> %d", before, got)
			}
		})
	}
}

func TestDarwinEngineerUC06AdmissionRemainsOptIn(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	identities := make(chan identityResult, 1)
	serverPath := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{
		EngineerWorkflow: func(_ context.Context, _ contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			return payload, nil
		},
	})
	payload := json.RawMessage(`{"legacy":"workflow"}`)
	identities <- identityResult{caller: contracts.AuthenticatedCaller{PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}}
	reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, payload)
	if reply.Error != "" || !bytes.Equal(reply.Payload, payload) {
		t.Fatalf("existing opt-in engineer workflow handler changed: %#v", reply)
	}
}

func startEngineerUnixServer(
	t *testing.T,
	ctx context.Context,
	identities <-chan identityResult,
	handlers broker.UnixHandlers,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "sx-")
	if err != nil {
		t.Fatal(err)
	}
	socketPath := filepath.Join(dir, "b.sock")
	if len(socketPath) >= 100 {
		t.Fatalf("temporary socket path is too long for Darwin: %q", socketPath)
	}
	resolve := func(ctx context.Context, _ *net.UnixConn) (contracts.AuthenticatedCaller, error) {
		select {
		case result := <-identities:
			return result.caller, result.err
		case <-ctx.Done():
			return contracts.AuthenticatedCaller{}, ctx.Err()
		}
	}
	serverCtx, stopServer := context.WithCancel(ctx)
	serverDone := make(chan error, 1)
	go func() { serverDone <- broker.ServeUnix(serverCtx, socketPath, resolve, handlers) }()
	t.Cleanup(func() {
		stopServer()
		select {
		case err := <-serverDone:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("Unix broker stopped with error: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("Unix broker did not stop after cancellation")
		}
		_ = os.RemoveAll(dir)
	})
	waitForSocket(t, ctx, socketPath)
	return socketPath
}

func receiveEngineerDispatch(t *testing.T, ctx context.Context, dispatches <-chan brokercontracts.WorkflowDispatch) brokercontracts.WorkflowDispatch {
	t.Helper()
	select {
	case dispatch := <-dispatches:
		return dispatch
	case <-ctx.Done():
		t.Fatalf("gateway did not dispatch to Code Evidence: %v", ctx.Err())
		return brokercontracts.WorkflowDispatch{}
	}
}

func assertEngineerDispatch(t *testing.T, dispatch brokercontracts.WorkflowDispatch, caller contracts.AuthenticatedCaller, want contracts.InvestigateFeature) {
	t.Helper()
	if dispatch.InvocationId == "" || dispatch.Caller != caller {
		t.Fatalf("gateway dispatch identity = %#v", dispatch)
	}
	got, ok := dispatch.Request.(contracts.InvestigateFeature)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("gateway dispatch request = %#v (%T), want %#v", dispatch.Request, dispatch.Request, want)
	}
}
