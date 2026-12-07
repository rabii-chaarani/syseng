//go:build windows && amd64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

func TestWindowsEngineerUC08KeepsOneAdmittedProviderSession(t *testing.T) {
	clientAccount := os.Getenv("SYSENG_IPC_FIXTURE_CLIENT")
	deniedAccount := os.Getenv("SYSENG_IPC_FIXTURE_DENIED")
	if clientAccount == "" || deniedAccount == "" {
		t.Fatal("native UC08 fixture requires two disposable Windows client accounts")
	}
	clientSID, _, _, err := windows.LookupSID("", clientAccount)
	if err != nil {
		t.Fatal(err)
	}
	caller := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: "project-exercise", Role: contracts.CallerRoleEngineer,
	}
	selection := brokercontracts.BoundModelSelection{
		Scope:      brokercontracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: "immutable-scenario"},
		ModelEntry: "model/system_model.sysml",
	}
	request := contracts.ExerciseScenario{
		ModelKey: "model-key", ScenarioKey: "Drive", SuppliedInputs: []string{"right=7", "left=3"},
	}
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name            string
		enabled         bool
		role            contracts.CallerRole
		wantWork        bool
		malformed       string
		invalidEnvelope bool
		wrongChannel    bool
		replayWitness   bool
		deniedAccount   bool
		revokedGrant    bool
		unregistered    bool
	}{
		{name: "disabled", role: contracts.CallerRoleEngineer},
		{name: "agent-refused", enabled: true, role: contracts.CallerRoleAgent},
		{name: "case-alias-refused", enabled: true, role: contracts.CallerRoleEngineer, invalidEnvelope: true},
		{name: "review-channel-refused", enabled: true, role: contracts.CallerRoleEngineer, wrongChannel: true},
		{name: "reused-witness-refused", enabled: true, role: contracts.CallerRoleEngineer, wantWork: true, replayWitness: true},
		{name: "admitted", enabled: true, role: contracts.CallerRoleEngineer, wantWork: true},
		{name: "acl-denied", enabled: true, role: contracts.CallerRoleEngineer, deniedAccount: true},
		{name: "unregistered-peer", enabled: true, role: contracts.CallerRoleEngineer, unregistered: true},
		{name: "revoked-grant", enabled: true, role: contracts.CallerRoleEngineer, revokedGrant: true},
		{name: "foreign-preparation-variant", enabled: true, role: contracts.CallerRoleEngineer, malformed: "prepare"},
		{name: "foreign-exercise-variant", enabled: true, role: contracts.CallerRoleEngineer, malformed: "exercise"},
		{name: "mutated-request-exchange", enabled: true, role: contracts.CallerRoleEngineer, malformed: "exchange"},
		{name: "foreign-scope", enabled: true, role: contracts.CallerRoleEngineer, malformed: "scope"},
		{name: "stale-snapshot-evidence", enabled: true, role: contracts.CallerRoleEngineer, malformed: "snapshot"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			var sessions, executes atomic.Int32
			resolvedName, binding := "Fixture::Drive", "bound-prepare-id"
			observations := brokercontracts.RunObservations{
				ActionOrder:  []string{"Fixture::Drive::readFirst", "Fixture::Drive::combine"},
				StateChanges: []string{"enter Fixture::ready"},
				Outputs:      []string{"Fixture::Drive::combined = 37"},
			}
			runner := func(providerCtx context.Context, port brokercontracts.ModelEvidencePort) error {
				sessions.Add(1)
				var scopeExchange brokercontracts.EvidenceExchange
				requestIDs := map[string]bool{}
				prepared := false
				for {
					select {
					case <-providerCtx.Done():
						return providerCtx.Err()
					case resolve := <-port.ResolveExerciseModel:
						if scopeExchange.RequestId != "" || resolve == nil || resolve.Caller != caller || resolve.ModelKey != request.ModelKey ||
							resolve.Exchange.InvocationId == "" || resolve.Exchange.RequestId == "" {
							return errors.New("incorrectly admitted model resolution")
						}
						scopeExchange = resolve.Exchange
						requestIDs[scopeExchange.RequestId] = true
						resolved := selection
						if test.malformed == "scope" {
							resolved.Scope.ProjectId = "foreign-project"
						}
						port.ResolvedSelection <- &brokercontracts.ModelSelectionResolutionResult{
							Exchange: resolve.Exchange, Bound: &resolved,
						}
					case call := <-port.Request:
						if call.Exchange == nil || call.Exchange.InvocationId != scopeExchange.InvocationId ||
							call.Exchange.RequestId == "" || requestIDs[call.Exchange.RequestId] ||
							call.Scope != selection.Scope || call.ModelEntry != selection.ModelEntry ||
							call.Scenario == nil || call.Scenario.ModelKey != request.ModelKey ||
							call.Scenario.ScenarioKey != request.ScenarioKey ||
							!reflect.DeepEqual(call.Scenario.SuppliedInputs, request.SuppliedInputs) {
							return errors.New("provider call escaped the admitted invocation")
						}
						requestIDs[call.Exchange.RequestId] = true
						result := brokercontracts.ModelEvidenceResult{Scope: call.Scope, Exchange: call.Exchange}
						switch call.Operation {
						case brokercontracts.ModelEvidenceOperationPrepareExercise:
							if prepared || call.PreparedBindingId != nil {
								return errors.New("duplicate or malformed preparation")
							}
							prepared = true
							result.ScenarioPreparation = &brokercontracts.ScenarioPreparation{
								Outcome: brokercontracts.ScenarioPreparationOutcomeReady, ResolvedScenario: &resolvedName,
								PreparedBindingId: &binding,
							}
							if test.malformed == "prepare" {
								result.TraceActions = &brokercontracts.TraceActionVerificationResult{}
							}
							if test.malformed == "snapshot" {
								result.Scope.SnapshotId = "stale-snapshot"
							}
							if test.malformed == "exchange" {
								call.Exchange.RequestId += "-foreign"
							}
						case brokercontracts.ModelEvidenceOperationExercise:
							if !prepared || call.PreparedBindingId == nil || *call.PreparedBindingId != binding {
								return errors.New("execution did not consume this session's preparation")
							}
							executes.Add(1)
							result.ScenarioExecutionStatus = brokercontracts.ScenarioExecutionStatusCompleted
							result.Observations = &observations
							if test.malformed == "exercise" {
								result.TraceActions = &brokercontracts.TraceActionVerificationResult{}
							}
						default:
							return errors.New("unexpected UC08 provider operation")
						}
						port.Result <- result
					}
				}
			}
			admission := gateway.NewEngineerUC08AdmissionWithProvider(test.enabled, runner)
			handler := broker.NewEngineerUC08WorkflowHandler(func(ctx context.Context, payload json.RawMessage) (contracts.ScenarioExerciseReply, error) {
				result, err := admission.AdmitEngineerScenario(ctx, payload)
				if err == nil && test.replayWitness {
					if _, replayErr := admission.AdmitEngineerScenario(ctx, payload); replayErr == nil {
						return contracts.ScenarioExerciseReply{}, errors.New("gateway accepted a replayed witness")
					}
				}
				return result, err
			})
			wire := payload
			if test.invalidEnvelope {
				wire = bytes.Replace(payload, []byte(`"modelKey"`), []byte(`"ModelKey"`), 1)
			}
			channel := "engineer.workflow"
			if test.wrongChannel {
				channel = "engineer.review"
			}
			account := clientAccount
			grant := &contracts.AuthenticatedCaller{PrincipalId: caller.PrincipalId, ProjectId: caller.ProjectId, Role: test.role}
			want := "channel did not return a valid reply"
			switch {
			case test.deniedAccount:
				account, grant, want = deniedAccount, nil, "windows:access-denied"
			case test.unregistered:
				grant, want = nil, "peer identity unavailable"
			case test.revokedGrant:
				want = "peer identity unavailable"
			case test.role != contracts.CallerRoleEngineer || test.wrongChannel:
				want = "channel is unavailable to this peer"
			case test.wantWork:
				reply, err := json.Marshal(contracts.ScenarioExerciseReply{
					Outcome: contracts.ScenarioOutcomeCompleted, Observations: &observations,
				})
				if err != nil {
					t.Fatal(err)
				}
				want = string(reply)
			}
			resolutions := exchangeWindowsUC08(t, ctx, clientSID, account, grant, test.revokedGrant, handler, channel, string(wire), want)
			wantResolutions := int32(1)
			if test.deniedAccount {
				wantResolutions = 0
			}
			wantSessions, wantExecutions := int32(0), int32(0)
			if test.wantWork || test.malformed != "" {
				wantSessions = 1
			}
			if test.wantWork || test.malformed == "exercise" {
				wantExecutions = 1
			}
			if resolutions != wantResolutions || sessions.Load() != wantSessions || executes.Load() != wantExecutions {
				t.Fatalf("resolver=%d sessions=%d executions=%d, want %d/%d/%d", resolutions, sessions.Load(), executes.Load(), wantResolutions, wantSessions, wantExecutions)
			}
			t.Logf("validated reply=%s resolver=%d sessions=%d executions=%d", want, resolutions, sessions.Load(), executes.Load())
		})
	}
}

func exchangeWindowsUC08(t *testing.T, ctx context.Context, clientSID *windows.SID, account string, caller *contracts.AuthenticatedCaller, revoked bool,
	handler func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error), channel, wire, want string,
) int32 {
	t.Helper()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	name := fmt.Sprintf(`\\.\pipe\syseng-uc08-%d-%d`, os.Getpid(), time.Now().UnixNano())
	type registration struct {
		pid     uint32
		created windows.Filetime
		handle  windows.Handle
		grant   broker.WindowsGrant
	}
	registered := make(chan registration, 1)
	var resolutions atomic.Int32
	resolve := func(_ context.Context, peer broker.WindowsPeer) (broker.WindowsGrant, error) {
		resolutions.Add(1)
		select {
		case record := <-registered:
			if peer.ProcessID == record.pid && peer.CreationTime == record.created {
				live, err := windows.WaitForSingleObject(record.handle, 0)
				if err == nil && live == uint32(windows.WAIT_TIMEOUT) {
					t.Logf("registered live Windows peer PID %d role=%s", peer.ProcessID, record.grant.Caller.Role)
					return record.grant, nil
				}
			}
		default:
		}
		return broker.WindowsGrant{}, errors.New("unregistered Windows peer")
	}
	done := make(chan error, 1)
	go func() {
		done <- broker.ServeNamedPipe(ctx, name, clientSID, resolve, broker.WindowsHandlers{EngineerWorkflow: handler})
	}()
	defer func() {
		stop()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("broker shutdown: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("broker did not stop after cancellation")
		}
	}()
	process := startWindowsIPCClient(t, account, name, channel, wire, want, "")
	if caller != nil {
		var created, exit, kernel, user windows.Filetime
		if err := windows.GetProcessTimes(process.Process, &created, &exit, &kernel, &user); err != nil {
			t.Fatal(err)
		}
		life, retire := context.WithCancel(ctx)
		defer retire()
		if revoked {
			retire()
		}
		registered <- registration{process.ProcessId, created, process.Process, broker.WindowsGrant{Caller: *caller, Context: life}}
	}
	finishWindowsIPCClient(t, process)
	return resolutions.Load()
}
