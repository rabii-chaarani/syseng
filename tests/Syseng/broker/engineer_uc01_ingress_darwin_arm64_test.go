package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

var uc01IngressRequest = contracts.RequestEarlySimulation{
	Revision: contracts.UC01RevisionBinding{
		StageName: "behaviour", RevisionKey: "r1",
		Fingerprint: "4d75c4f28d6e5de9edb06931743f88c7020a0ca72a3b09571a600cde362e0f2e",
	},
	ScenarioId: "UC01ProbeEntry::Quick",
}

const uc01UnavailableReason = "selection unavailable at the controlled owner"

func TestEngineerUC01IngressCLI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	requests := make(chan contracts.EngineerCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
	replies <- contracts.EarlySimulationReply{Outcome: contracts.UC01OutcomeUnavailable, Reason: uc01UnavailableReason}
	args := []string{"simulate-early", "--stage", uc01IngressRequest.Revision.StageName,
		"--revision", uc01IngressRequest.Revision.RevisionKey, "--fingerprint", uc01IngressRequest.Revision.Fingerprint,
		"--scenario", uc01IngressRequest.ScenarioId}
	var output bytes.Buffer
	if err := engineercli.Run(ctx, args, peer, &output); err != nil {
		t.Fatalf("enabled CLI could not dispatch the catalogued request: %v", err)
	}
	select {
	case observed := <-requests:
		if observed != uc01IngressRequest {
			t.Fatalf("typed CLI request = %+v", observed)
		}
	default:
		t.Fatal("CLI returned without a typed request")
	}
	requireUC01Unavailable(t, output.Bytes())
	rejected := make(chan contracts.EngineerCall, 1)
	peer.Request = rejected
	if err := engineercli.Run(ctx, args[:len(args)-1], peer, &output); err == nil || len(rejected) != 0 {
		t.Fatalf("CLI accepted a missing scenario: error=%v dispatches=%d", err, len(rejected))
	}
}

func TestEngineerUC01IngressProtectedRoute(t *testing.T) {
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	wrongProject := engineer
	wrongProject.ProjectId = "project-b"
	wrongRole := engineer
	wrongRole.Role = contracts.CallerRoleAgent
	providerDispatch := make(chan brokercontracts.WorkflowDispatch)
	staged := make(chan *brokercontracts.StagedWorkflowResult)
	observed := make(chan brokercontracts.WorkflowDispatch, 8)

	legacy := broker.NewEngineerUC06WorkflowHandler(func(context.Context, json.RawMessage) (contracts.InvestigationReply, error) {
		return contracts.InvestigationReply{}, nil
	})
	handlers := broker.UnixHandlers{EngineerWorkflow: legacy}
	socket, ctx, identities := startUC01IngressSocket(t, handlers)
	payload, err := json.Marshal(struct {
		Operation string                           `json:"operation"`
		Request   contracts.RequestEarlySimulation `json:"request"`
	}{"simulate-early", uc01IngressRequest})
	if err != nil {
		t.Fatal(err)
	}
	identities <- identityResult{caller: engineer}
	if reply := exchangeIPC(t, ctx, socket, ipcEngineerWorkflow, payload); reply.Error == "" {
		t.Fatal("default endpoint accepted a disabled early simulation")
	}

	// Probe for the opt-in on the baseline while still exercising its actual endpoint.
	if optIn, ok := any(&handlers).(interface {
		EnableEarlySimulation(string, brokercontracts.WorkflowDispatchPortPeer) error
	}); ok {
		if err := optIn.EnableEarlySimulation(engineer.ProjectId, brokercontracts.WorkflowDispatchPortPeer{
			Dispatch: providerDispatch, Staged: staged,
		}); err != nil {
			t.Fatal(err)
		}
	}
	configured := handlers.EngineerWorkflow
	handlers.EngineerWorkflow = func(ctx context.Context, caller contracts.AuthenticatedCaller, raw json.RawMessage) (json.RawMessage, error) {
		reply, err := configured(ctx, caller, raw)
		if err == nil && bytes.Equal(raw, payload) {
			if _, err := configured(ctx, caller, raw); err == nil {
				return nil, errors.New("the same authenticated delivery was admitted twice")
			}
		}
		return reply, err
	}
	socket, ctx, identities = startUC01IngressSocket(t, handlers)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case dispatch := <-providerDispatch:
				observed <- dispatch
				reply := contracts.EarlySimulationReply{Outcome: contracts.UC01OutcomeUnavailable, Reason: uc01UnavailableReason,
					Target: brokercontracts.UC01EarlyTarget{AttemptId: dispatch.InvocationId, Revision: uc01IngressRequest.Revision, ScenarioId: uc01IngressRequest.ScenarioId}}
				select {
				case staged <- &brokercontracts.StagedWorkflowResult{Reply: reply}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	malformed := json.RawMessage(`{"operation":"simulate-early","request":{"scenarioId":"x","caller":{"role":"engineer"}}}`)
	for _, denied := range []struct {
		name string
		id   identityResult
		wire json.RawMessage
	}{
		{"missing", identityResult{}, payload},
		{"revoked", identityResult{err: errors.New("grant revoked")}, payload},
		{"role", identityResult{caller: wrongRole}, payload},
		{"project", identityResult{caller: wrongProject}, payload},
		{"malformed", identityResult{caller: engineer}, malformed},
	} {
		t.Run(denied.name, func(t *testing.T) {
			identities <- denied.id
			if got := exchangeIPC(t, ctx, socket, ipcEngineerWorkflow, denied.wire); got.Error == "" || len(observed) != 0 {
				t.Fatalf("prohibited ingress reached Design Control: reply=%+v dispatches=%d", got, len(observed))
			}
		})
	}
	identities <- identityResult{caller: engineer}
	uc06 := json.RawMessage(`{"model":{"snapshotKey":"snapshot","modelEntry":"Entry.sysml"},"symptoms":[]}`)
	if reply := exchangeIPC(t, ctx, socket, ipcEngineerWorkflow, uc06); reply.Error != "" || len(observed) != 0 {
		t.Fatalf("UC06 wire control failed: %+v", reply)
	}

	var last string
	for range 2 {
		identities <- identityResult{caller: engineer}
		reply := exchangeIPC(t, ctx, socket, ipcEngineerWorkflow, payload)
		if reply.Error != "" {
			t.Fatalf("authorized simulate-early never reached Design Control: %s", reply.Error)
		}
		unavailable := requireUC01Unavailable(t, reply.Payload)
		if len(observed) != 1 {
			t.Fatalf("one authenticated request and its replay produced %d dispatches", len(observed))
		}
		dispatch := <-observed
		if dispatch.Request != uc01IngressRequest || dispatch.Caller != engineer || dispatch.InvocationId == "" ||
			dispatch.InvocationId == last || unavailable.Target.AttemptId != dispatch.InvocationId {
			t.Fatalf("uncorrelated Design Control request or reply: dispatch=%+v reply=%+v", dispatch, unavailable)
		}
		last = dispatch.InvocationId
	}
}

func requireUC01Unavailable(t *testing.T, data []byte) contracts.EarlySimulationReply {
	t.Helper()
	var reply contracts.EarlySimulationReply
	if err := json.Unmarshal(data, &reply); err != nil || reply.Outcome != contracts.UC01OutcomeUnavailable ||
		reply.Reason != uc01UnavailableReason || reply.Started != nil || reply.EarlyEvidence != nil {
		t.Fatalf("expected typed unavailable response without run evidence: %s (%v)", data, err)
	}
	return reply
}

func startUC01IngressSocket(t *testing.T, handlers broker.UnixHandlers) (string, context.Context, chan<- identityResult) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	dir, err := os.MkdirTemp("/tmp", "sx-")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "b.sock")
	resolved := make(chan identityResult, 1)
	finished := make(chan error, 1)
	go func() {
		finished <- broker.ServeUnix(ctx, socket, func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) {
			select {
			case r := <-resolved:
				return r.caller, r.err
			case <-ctx.Done():
				return contracts.AuthenticatedCaller{}, ctx.Err()
			}
		}, handlers)
	}()
	t.Cleanup(func() {
		cancel()
		defer os.RemoveAll(dir)
		select {
		case err := <-finished:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("protected socket stopped with %v", err)
			}
		case <-time.After(time.Second):
			t.Error("protected socket did not stop")
		}
	})
	waitForSocket(t, ctx, socket)
	return socket, ctx, resolved
}
