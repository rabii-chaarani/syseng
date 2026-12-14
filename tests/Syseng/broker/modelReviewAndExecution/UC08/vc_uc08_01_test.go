// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	component "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

type uc08Example struct {
	name         string
	inputs       []string
	reason       string
	observations *broker.RunObservations
	trace        []string
}

func uc08Reason(reason string) *string {
	if reason == "" {
		return nil
	}
	return &reason
}

func uc08Providers(t *testing.T, request broker.ScenarioRequest) modelruntime.Providers {
	t.Helper()
	check := func(selection broker.ScenarioRequest, phase string) {
		t.Helper()
		if selection.ModelKey != request.ModelKey || selection.ScenarioKey != request.ScenarioKey ||
			!slices.Equal(selection.SuppliedInputs, request.SuppliedInputs) {
			t.Fatalf("%s received request %+v, want %+v", phase, selection, request)
		}
	}

	resolved := request.ModelKey + "::" + request.ScenarioKey
	checkScenario := func(selection broker.ScenarioRequest, scenario, phase string) {
		t.Helper()
		check(selection, phase)
		if scenario != resolved {
			t.Fatalf("%s received scenario %q, want %q", phase, scenario, resolved)
		}
	}

	providers := make(modelruntime.Providers)
	name, provider := component.BindSysengUC08WorkflowExerciseScenarioWorkflowReadModelProvider(
		func(_ context.Context, input component.SysengUC08WorkflowExerciseScenarioWorkflowReadModelProviderInput) (component.SysengUC08WorkflowExerciseScenarioWorkflowReadModelProviderOutput, error) {
			check(input.Selection, "readModel")
			var result component.SysengUC08WorkflowExerciseScenarioWorkflowReadModelProviderOutput
			if slices.Contains(input.Selection.SuppliedInputs, "unreadable") {
				result.Blocker = uc08Reason("cannot read M")
			}
			return result, nil
		},
	)
	providers[name] = provider

	name, provider = component.BindSysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProvider(
		func(_ context.Context, input component.SysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProviderInput) (component.SysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProviderOutput, error) {
			check(input.Selection, "resolveSelection")
			var result component.SysengUC08WorkflowExerciseScenarioWorkflowResolveSelectionProviderOutput
			if slices.Contains(input.Selection.SuppliedInputs, "unresolved") {
				result.Blocker = uc08Reason("no scenario S")
			} else {
				result.ResolvedScenario = uc08Reason(input.Selection.ModelKey + "::" + input.Selection.ScenarioKey)
			}
			return result, nil
		},
	)
	providers[name] = provider

	name, provider = component.BindSysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProvider(
		func(_ context.Context, input component.SysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProviderInput) (component.SysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProviderOutput, error) {
			checkScenario(input.Selection, input.Scenario, "checkInputs")
			var result component.SysengUC08WorkflowExerciseScenarioWorkflowCheckInputsProviderOutput
			if slices.Equal(input.Selection.SuppliedInputs, []string{"missingInput"}) {
				result.Blocker = uc08Reason("missing input speed")
			}
			return result, nil
		},
	)
	providers[name] = provider

	name, provider = component.BindSysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProvider(
		func(_ context.Context, input component.SysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProviderInput) (component.SysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProviderOutput, error) {
			checkScenario(input.Selection, input.Scenario, "checkStartBehaviour")
			var result component.SysengUC08WorkflowExerciseScenarioWorkflowCheckStartBehaviourProviderOutput
			if slices.Equal(input.Selection.SuppliedInputs, []string{"missingBehaviour"}) {
				result.Blocker = uc08Reason("missing start action")
			}
			return result, nil
		},
	)
	providers[name] = provider

	name, provider = component.BindSysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProvider(
		func(_ context.Context, input component.SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderInput) (component.SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput, error) {
			checkScenario(input.Selection, input.Scenario, "runScenario")
			var result component.SysengUC08WorkflowExerciseScenarioWorkflowRunScenarioProviderOutput
			result.Observed = &broker.RunObservations{}
			if len(input.Selection.SuppliedInputs) != 1 {
				t.Fatalf("runScenario received %v, want one modeled input", input.Selection.SuppliedInputs)
			}
			mode := input.Selection.SuppliedInputs[0]
			if mode != "immediateStop" {
				result.Observed.StateChanges = []string{"entered " + input.Scenario + " " + mode}
				result.Observed.Outputs = []string{input.Selection.ModelKey + " " + mode}
			}
			switch mode {
			case "fast":
				result.Observed.ActionOrder = []string{"begin", "finish"}
			case "slow":
				result.Observed.ActionOrder = []string{"begin", "sample", "sample", "finish"}
			case "missingLater":
				result.Observed.ActionOrder = []string{"begin"}
				result.StopCause = uc08Reason("missing downstream behaviour")
			case "timedOut":
				result.Observed.ActionOrder = []string{"begin", "sample"}
				result.StopCause = uc08Reason("timer interrupted execution")
			case "immediateStop":
				result.StopCause = uc08Reason("execution interrupted at start")
			default:
				t.Fatalf("unexpected runScenario mode %q", mode)
			}
			return result, nil
		},
	)
	providers[name] = provider
	return providers
}

func uc08Check(t *testing.T, example uc08Example) {
	t.Helper()
	request := broker.ScenarioRequest{ModelKey: "M", ScenarioKey: "S", SuppliedInputs: example.inputs}
	providers := uc08Providers(t, request)
	result, trace, err := component.RunExerciseScenarioWorkflow(context.Background(),
		component.ExerciseScenarioWorkflowInput{Request: request}, providers)
	if err != nil {
		t.Fatalf("workflow error %v, trace %v", err, trace)
	}
	if want := uc08Reason(example.reason); (result.Reason == nil) != (want == nil) ||
		(want != nil && *result.Reason != *want) {
		if result.Reason == nil {
			t.Fatalf("absent reason, want %q", example.reason)
		}
		t.Fatalf("reason %q, want %q", *result.Reason, example.reason)
	}
	actual := result.Observations
	expected := example.observations
	if (actual == nil) != (expected == nil) {
		t.Fatalf("observations %+v, want %+v", actual, expected)
	}
	if expected != nil && (!slices.Equal(actual.ActionOrder, expected.ActionOrder) ||
		!slices.Equal(actual.StateChanges, expected.StateChanges) ||
		!slices.Equal(actual.Outputs, expected.Outputs)) {
		t.Fatalf("observations %+v, want %+v", actual, expected)
	}

	const prefix = "SysengUC08Workflow::ExerciseScenarioWorkflow::"
	var actualSteps, actualProviders, expectedProviders []string
	for _, item := range trace {
		switch item.Kind {
		case "action":
			actualSteps = append(actualSteps, strings.TrimPrefix(item.Name, prefix))
		case "provider":
			actualProviders = append(actualProviders, strings.TrimPrefix(item.Name, prefix))
		}
	}
	for _, item := range example.trace {
		if _, hasProvider := providers[prefix+item]; hasProvider {
			expectedProviders = append(expectedProviders, item)
		}
	}
	if !slices.Equal(actualSteps, example.trace) {
		t.Fatalf("action trace %v, want %v", actualSteps, example.trace)
	}
	if !slices.Equal(actualProviders, expectedProviders) {
		t.Fatalf("provider trace %v, want %v", actualProviders, expectedProviders)
	}
}

func TestVCUC0801(t *testing.T) {
	completed := []string{"readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario", "returnCompleted"}
	for _, example := range []uc08Example{
		{name: "fast", inputs: []string{"fast"}, trace: completed, observations: &broker.RunObservations{
			ActionOrder: []string{"begin", "finish"}, StateChanges: []string{"entered M::S fast"}, Outputs: []string{"M fast"},
		}},
		{name: "slow", inputs: []string{"slow"}, trace: completed, observations: &broker.RunObservations{
			ActionOrder: []string{"begin", "sample", "sample", "finish"}, StateChanges: []string{"entered M::S slow"}, Outputs: []string{"M slow"},
		}},
	} {
		t.Run(example.name, func(t *testing.T) { uc08Check(t, example) })
	}
}
