//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEngineerUC06AdmissionDrainsCanceledReply(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 6*time.Second)
	defer stop()
	connections := broker.NewConnections()
	admission := operationgateway.NewEngineerUC06Admission(connections.SysengBrokerGatewayEvidence)
	owner := connections.SysengBrokerCodeEvidenceWork
	firstReceived := make(chan struct{})
	releaseFirstReply := make(chan struct{})
	firstReplyPending := make(chan struct{})
	var dispatchCount atomic.Int32
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case dispatch := <-owner.Dispatch:
				if dispatchCount.Add(1) == 1 {
					close(firstReceived)
					select {
					case <-ctx.Done():
						return
					case <-releaseFirstReply:
					}
					close(firstReplyPending)
				}
				clarification := dispatch.Request.(contracts.InvestigateFeature).Symptoms[0]
				select {
				case <-ctx.Done():
					return
				case owner.Staged <- &brokercontracts.StagedWorkflowResult{
					Reply: contracts.InvestigationReply{Clarification: &clarification},
				}:
				}
			}
		}
	}()

	firstPayload := json.RawMessage(`{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"revision"},"symptoms":["first"]}`)
	secondPayload := json.RawMessage(`{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"revision"},"symptoms":["fresh"]}`)
	admit := func(handlerCtx context.Context, payload json.RawMessage) (contracts.InvestigationReply, error) {
		if bytes.Equal(payload, firstPayload) {
			callCtx, cancel := context.WithCancel(handlerCtx)
			defer cancel()
			go func() {
				select {
				case <-firstReceived:
					cancel()
				case <-callCtx.Done():
				}
			}()
			return admission.AdmitEngineerInvestigation(callCtx, payload)
		}
		callCtx, cancel := context.WithTimeout(handlerCtx, time.Second)
		defer cancel()
		return admission.AdmitEngineerInvestigation(callCtx, payload)
	}

	identities := make(chan identityResult, 1)
	serverPath := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{
		EngineerWorkflow: broker.NewEngineerUC06WorkflowHandler(admit),
	})
	engineer := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer,
	}
	identities <- identityResult{caller: engineer}
	if reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, firstPayload); reply.Error == "" {
		t.Fatal("canceled first admission returned success")
	}
	if got := dispatchCount.Load(); got != 1 {
		t.Fatalf("first request reached Code Evidence %d times, want 1", got)
	}
	close(releaseFirstReply)
	select {
	case <-firstReplyPending:
	case <-ctx.Done():
		t.Fatal("the first owner reply never became outstanding")
	}

	identities <- identityResult{caller: engineer}
	reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, secondPayload)
	if reply.Error != "" {
		t.Fatalf("fresh admission failed with owner dispatch count %d: %s", dispatchCount.Load(), reply.Error)
	}
	var decoded contracts.InvestigationReply
	if err := json.Unmarshal(reply.Payload, &decoded); err != nil || decoded.Clarification == nil || *decoded.Clarification != "fresh" {
		t.Fatalf("fresh admission received a reply for another invocation: %s", reply.Payload)
	}
}

func TestEngineerUC06AdmissionRejectsIncompleteModelShape(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 6*time.Second)
	defer stop()
	connections := broker.NewConnections()
	admission := operationgateway.NewEngineerUC06Admission(connections.SysengBrokerGatewayEvidence)
	go func() { _ = codeevidence.Run(ctx, connections.SysengBrokerCodeEvidenceWork) }()
	identities := make(chan identityResult, 1)
	serverPath := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{
		EngineerWorkflow: broker.NewEngineerUC06WorkflowHandler(func(ctx context.Context, payload json.RawMessage) (contracts.InvestigationReply, error) {
			return admission.AdmitEngineerInvestigation(ctx, payload)
		}),
	})
	engineer := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer,
	}
	t.Run("actual owner missing selection clarification", func(t *testing.T) {
		identities <- identityResult{caller: engineer}
		reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, json.RawMessage(`{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"revision"},"symptoms":[]}`))
		var decoded contracts.InvestigationReply
		if err := json.Unmarshal(reply.Payload, &decoded); reply.Error != "" || err != nil || decoded.Clarification == nil || *decoded.Clarification != "missing selection" {
			t.Fatalf("actual Code Evidence did not return modeled clarification: %#v (%v)", reply, err)
		}
	})
	for name, payload := range map[string]string{
		"absent model":          `{"symptoms":[]}`,
		"null model":            `{"model":null,"symptoms":[]}`,
		"absent model entry":    `{"model":{"snapshotKey":"revision"},"symptoms":[]}`,
		"absent snapshot key":   `{"model":{"modelEntry":"model/system_model.sysml"},"symptoms":[]}`,
		"null model entry":      `{"model":{"modelEntry":null,"snapshotKey":"revision"},"symptoms":[]}`,
		"absent repository key": `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"revision"},"repository":{},"symptoms":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			identities <- identityResult{caller: engineer}
			reply := exchangeIPC(t, ctx, serverPath, ipcEngineerWorkflow, json.RawMessage(payload))
			if reply.Error == "" {
				t.Fatalf("malformed request got successful UC06 reply %s", reply.Payload)
			}
		})
	}
}

func TestEngineerUC06AdmissionRequiresProtectedIngress(t *testing.T) {
	called := false
	handler := broker.NewEngineerUC06WorkflowHandler(func(context.Context, json.RawMessage) (contracts.InvestigationReply, error) {
		called = true
		return contracts.InvestigationReply{}, nil
	})
	caller := contracts.AuthenticatedCaller{PrincipalId: "engineer-1", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	payload := json.RawMessage(`{"model":{"snapshotKey":"revision","modelEntry":"model/system_model.sysml"},"symptoms":[]}`)
	if _, err := handler(t.Context(), caller, payload); err == nil || called {
		t.Fatalf("unverified call reached admission: called=%t, err=%v", called, err)
	}
}
