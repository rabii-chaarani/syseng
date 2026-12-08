//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEngineerUC08KeepsOneAdmittedProviderSession(t *testing.T) {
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
	}{
		{name: "disabled", role: contracts.CallerRoleEngineer},
		{name: "agent-refused", enabled: true, role: contracts.CallerRoleAgent},
		{name: "case-alias-refused", enabled: true, role: contracts.CallerRoleEngineer, invalidEnvelope: true},
		{name: "review-channel-refused", enabled: true, role: contracts.CallerRoleEngineer, wrongChannel: true},
		{name: "reused-witness-refused", enabled: true, role: contracts.CallerRoleEngineer, wantWork: true, replayWitness: true},
		{name: "admitted", enabled: true, role: contracts.CallerRoleEngineer, wantWork: true},
		{name: "foreign-preparation-variant", enabled: true, role: contracts.CallerRoleEngineer, malformed: "prepare"},
		{name: "foreign-exercise-variant", enabled: true, role: contracts.CallerRoleEngineer, malformed: "exercise"},
		{name: "mutated-request-exchange", enabled: true, role: contracts.CallerRoleEngineer, malformed: "exchange"},
		{name: "foreign-scope", enabled: true, role: contracts.CallerRoleEngineer, malformed: "scope"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			identities := make(chan identityResult, 1)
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
						if resolve == nil || resolve.Caller != caller || resolve.ModelKey != request.ModelKey ||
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
			path := startEngineerUnixServer(t, ctx, identities, broker.UnixHandlers{EngineerWorkflow: handler})
			peer := caller
			peer.Role = test.role
			identities <- identityResult{caller: peer}
			wire := payload
			if test.invalidEnvelope {
				wire = bytes.Replace(payload, []byte(`"modelKey"`), []byte(`"ModelKey"`), 1)
			}
			channel := ipcEngineerWorkflow
			if test.wrongChannel {
				channel = ipcEngineerReview
			}
			reply := exchangeIPC(t, ctx, path, channel, wire)
			if test.malformed != "" {
				var expectedExecutions int32
				if test.malformed == "exercise" {
					expectedExecutions = 1
				}
				if reply.Error == "" || sessions.Load() != 1 || executes.Load() != expectedExecutions {
					t.Fatalf("malformed evidence advanced the workflow: %+v (sessions=%d, executes=%d)", reply, sessions.Load(), executes.Load())
				}
				return
			}
			if !test.wantWork {
				if reply.Error == "" || sessions.Load() != 0 || executes.Load() != 0 {
					t.Fatalf("unauthorized call reached the provider: %+v", reply)
				}
				return
			}
			var scenario contracts.ScenarioExerciseReply
			if reply.Error != "" {
				t.Fatal(reply.Error)
			}
			if err := json.Unmarshal(reply.Payload, &scenario); err != nil {
				t.Fatal(err)
			}
			if scenario.Outcome != contracts.ScenarioOutcomeCompleted || scenario.Reason != nil ||
				!reflect.DeepEqual(scenario.Observations, &observations) || sessions.Load() != 1 || executes.Load() != 1 {
				t.Fatalf("incorrect authenticated exercise outcome: %+v (sessions=%d, executes=%d)", scenario, sessions.Load(), executes.Load())
			}
		})
	}
}
