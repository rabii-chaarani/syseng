package verification_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	component "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
)

type scopedScenarioEvidence struct {
	prepare func(context.Context, broker.ScenarioRequest) (broker.ScenarioPreparation, error)
	execute func(context.Context, broker.ScenarioRequest, string) (broker.ModelEvidenceResult, error)
}

func (p scopedScenarioEvidence) Prepare(ctx context.Context, request broker.ScenarioRequest) (broker.ScenarioPreparation, error) {
	return p.prepare(ctx, request)
}

func (p scopedScenarioEvidence) Execute(ctx context.Context, request broker.ScenarioRequest, binding string) (broker.ModelEvidenceResult, error) {
	return p.execute(ctx, request, binding)
}

func TestAdmittedScenarioOwner(t *testing.T) {
	resolved, binding := "ActualPackage::ResolvedScenario", "binding-exercise-1"
	unreadable, unresolved := "cannot read selected model", "scenario selection missing"
	missingInput, missingStart := "missing duration input", "no start behaviour"
	denied, missingLater, stopped := "runner denied before entry", "missing later action", "stopped before any observation"
	evidence := &broker.RunObservations{
		ActionOrder:  []string{"begin", "sample", "sample", "finish"},
		StateChanges: []string{"before", "sampled", "sampled", "done"},
		Outputs:      []string{"0", "repeat", "repeat", "result"},
	}
	partial := &broker.RunObservations{ActionOrder: []string{"begin", "sample"}, StateChanges: []string{"before"}, Outputs: []string{"0"}}
	empty := &broker.RunObservations{}
	ready := broker.ScenarioPreparation{Outcome: broker.ScenarioPreparationOutcomeReady, ResolvedScenario: &resolved, PreparedBindingId: &binding}
	readBlocked := broker.ScenarioPreparation{Outcome: broker.ScenarioPreparationOutcomeUnreadableModel, Reason: &unreadable}
	selectionBlocked := broker.ScenarioPreparation{Outcome: broker.ScenarioPreparationOutcomeUnresolvedScenario, Reason: &unresolved}
	inputBlocked := broker.ScenarioPreparation{Outcome: broker.ScenarioPreparationOutcomeMissingInput, Reason: &missingInput, ResolvedScenario: &resolved}
	startBlocked := broker.ScenarioPreparation{Outcome: broker.ScenarioPreparationOutcomeMissingStartBehaviour, Reason: &missingStart, ResolvedScenario: &resolved}
	providerFailure := errors.New("scoped evidence channel failed")
	names := []string{"readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario"}
	for _, tc := range []struct {
		name          string
		prep          broker.ScenarioPreparation
		terminal      broker.ModelEvidenceResult
		providerError error
		stages        int
		last          string
		wantReason    *string
		wantObs       *broker.RunObservations
		wantError     bool
	}{
		{name: "unreadable", prep: readBlocked, stages: 1, last: "reportUnreadable", wantReason: &unreadable},
		{name: "unresolved", prep: selectionBlocked, stages: 2, last: "reportSelection", wantReason: &unresolved},
		{name: "missing input", prep: inputBlocked, stages: 3, last: "reportMissingInput", wantReason: &missingInput},
		{name: "missing start", prep: startBlocked, stages: 4, last: "reportMissingBehaviour", wantReason: &missingStart},
		{name: "launch denied", prep: ready, stages: 5, last: "reportLaunchFailure", terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusNotStarted, Blocker: &denied}, wantReason: &denied},
		{name: "completed repeated observations", prep: ready, stages: 5, last: "returnCompleted", terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusCompleted, Observations: evidence}, wantObs: evidence},
		{name: "missing later behaviour", prep: ready, stages: 5, last: "reportInterruption", terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusInterrupted, Blocker: &missingLater, Observations: partial}, wantReason: &missingLater, wantObs: partial},
		{name: "interrupted before first observation", prep: ready, stages: 5, last: "reportInterruption", terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusInterrupted, Blocker: &stopped, Observations: empty}, wantReason: &stopped, wantObs: empty},
		{name: "missing preparation outcome", stages: 1, wantError: true},
		{name: "ready without binding", prep: broker.ScenarioPreparation{Outcome: broker.ScenarioPreparationOutcomeReady, ResolvedScenario: &resolved}, stages: 1, wantError: true},
		{name: "later blocker without resolved scenario", prep: broker.ScenarioPreparation{Outcome: broker.ScenarioPreparationOutcomeMissingInput, Reason: &missingInput}, stages: 1, wantError: true},
		{name: "missing terminal status", prep: ready, stages: 5, terminal: broker.ModelEvidenceResult{Observations: evidence}, wantError: true},
		{name: "unestablished terminal status", prep: ready, stages: 5, terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusUnestablished, Observations: evidence}, wantError: true},
		{name: "contradictory denial", prep: ready, stages: 5, terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusNotStarted, Blocker: &denied, Observations: empty}, wantError: true},
		{name: "contradictory completion", prep: ready, stages: 5, terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusCompleted, Blocker: &stopped, Observations: evidence}, wantError: true},
		{name: "interruption missing record", prep: ready, stages: 5, terminal: broker.ModelEvidenceResult{ScenarioExecutionStatus: broker.ScenarioExecutionStatusInterrupted, Blocker: &stopped}, wantError: true},
		{name: "preparation transport failure", stages: 1, providerError: providerFailure, wantError: true},
		{name: "execution transport failure", prep: ready, stages: 5, providerError: providerFailure, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			request := broker.ScenarioRequest{ModelKey: "model-entry", ScenarioKey: "submitted-alias", SuppliedInputs: []string{"duration=2", "mode=fast", "duration=2"}}
			var calls []string
			check := func(gotCtx context.Context, got broker.ScenarioRequest) {
				t.Helper()
				if gotCtx != ctx || !reflect.DeepEqual(got, request) {
					t.Fatalf("provider selection = %+v, want %+v with invocation context", got, request)
				}
			}
			provider := scopedScenarioEvidence{
				prepare: func(ctx context.Context, got broker.ScenarioRequest) (broker.ScenarioPreparation, error) {
					check(ctx, got)
					calls = append(calls, "prepare")
					if tc.stages == 1 {
						return tc.prep, tc.providerError
					}
					return tc.prep, nil
				},
				execute: func(ctx context.Context, got broker.ScenarioRequest, gotBinding string) (broker.ModelEvidenceResult, error) {
					check(ctx, got)
					calls = append(calls, "execute")
					if gotBinding != binding {
						t.Fatalf("execution binding = %q, want %q", gotBinding, binding)
					}
					return tc.terminal, tc.providerError
				},
			}
			result, trace, err := component.RunAdmittedScenario(ctx, request, provider)
			if (err != nil) != tc.wantError || (tc.providerError != nil && !errors.Is(err, tc.providerError)) {
				t.Fatalf("error = %v, want failure %t with cause %v", err, tc.wantError, tc.providerError)
			}
			wantCalls := []string{"prepare"}
			if tc.stages == 5 {
				wantCalls = append(wantCalls, "execute")
			}
			if !slices.Equal(calls, wantCalls) {
				t.Fatalf("evidence calls = %v, want %v", calls, wantCalls)
			}
			if !reflect.DeepEqual(result.Reason, tc.wantReason) {
				t.Fatalf("reason = %v, want %v", result.Reason, tc.wantReason)
			}
			actual, expected := result.Observations, tc.wantObs
			if (actual == nil) != (expected == nil) ||
				(expected != nil && (!slices.Equal(actual.ActionOrder, expected.ActionOrder) ||
					!slices.Equal(actual.StateChanges, expected.StateChanges) || !slices.Equal(actual.Outputs, expected.Outputs))) {
				t.Fatalf("observations = %+v, want %+v", actual, expected)
			}
			const lifecyclePrefix = "SysengUC08Lifecycle::ExerciseInvocationLifecycle::"
			const workflowPrefix = "SysengUC08Workflow::ExerciseScenarioWorkflow::"
			var providers, actions, lifecycle []string
			for _, step := range trace {
				if name, ok := strings.CutPrefix(step.Name, lifecyclePrefix); ok {
					if step.Kind == "state" || step.Kind == "transition" || strings.HasSuffix(name, "::retainReply") {
						lifecycle = append(lifecycle, name)
					}
				}
				name, ok := strings.CutPrefix(step.Name, workflowPrefix)
				if !ok {
					continue
				}
				switch step.Kind {
				case "provider":
					providers = append(providers, name)
				case "action":
					actions = append(actions, name)
				}
			}
			wantActions := slices.Clone(names[:tc.stages])
			if tc.last != "" {
				wantActions = append(wantActions, tc.last)
			}
			if tc.wantError {
				if len(lifecycle) != 0 || !strings.Contains(err.Error(), workflowPrefix+names[tc.stages-1]) {
					t.Fatalf("failed at %v with lifecycle trace %v, want provider %s and no committed lifecycle", err, lifecycle, names[tc.stages-1])
				}
			} else {
				if !slices.Equal(actions, wantActions) || !slices.Equal(providers, names[:tc.stages]) {
					t.Fatalf("trace actions %v and providers %v, want %v and %v", actions, providers, wantActions, names[:tc.stages])
				}
				terminal, transition := "blockedBeforeStart", "rejectStart"
				if tc.wantObs != nil {
					terminal, transition = "completed", "finishExercise"
					if tc.wantReason != nil {
						terminal, transition = "interrupted", "interruptExercise"
					}
				}
				wantLifecycle := []string{"evaluating", "evaluating::evaluate::retainReply", transition, terminal}
				if !slices.Equal(lifecycle, wantLifecycle) {
					t.Fatalf("lifecycle trace = %v, want %v", lifecycle, wantLifecycle)
				}
			}
			if tc.name == "completed repeated observations" {
				for i := range providers {
					providers[i] = "SysengUC08Workflow::ExerciseScenarioWorkflow::" + providers[i]
				}
				witness, err := json.Marshal(providers)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("UC08_PROVIDER_WITNESS %s", witness)
			}
		})
	}
}
