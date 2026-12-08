package modeladapter_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestPrepareExerciseReturnsExactOneUseBindingWithoutRunningScenario(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "snapshot-12"}
	root := writeScenarioModel(t, scenarioModelWithStart)
	harness := startScenarioAdapter(t, root, scope)
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-12", RequestId: "request-44"}
	selection := resolveExerciseModel(t, harness, exchange, identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}, "model/system_model.sysml")
	if selection.Exchange != exchange || selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		if selection.ReadFailure != nil {
			t.Fatalf("selected scenario model could not be read: %s", selection.ReadFailure.Reason)
		}
		t.Fatalf("authenticated exercise model was not bound: %+v", selection)
	}
	if selection.Bound.Scope != scope || selection.Bound.ModelEntry != "model/system_model.sysml" {
		t.Fatalf("exercise model binding changed the immutable scope or entry: %+v", selection.Bound)
	}

	call := scenarioPreparationCall(scope, exchange, selection.Bound.ModelEntry, "model/system_model.sysml", "Drive", []string{
		"samples=first", "speed=slow", "count=3", "samples=first",
	})
	result := prepareExercise(t, harness, call)
	preparation := result.ScenarioPreparation
	if result.Scope != scope || result.Exchange == nil || *result.Exchange != *call.Exchange || result.Blocker != nil || preparation == nil {
		if result.Blocker != nil {
			t.Fatalf("scenario preparation was blocked: %s", *result.Blocker)
		}
		t.Fatalf("scenario preparation did not return its correlated result: %+v", result)
	}
	if preparation.Outcome != contracts.ScenarioPreparationOutcomeReady || preparation.Reason != nil || preparation.ResolvedScenario == nil || *preparation.ResolvedScenario != "ScenarioFixture::Drive" || preparation.PreparedBindingId == nil || *preparation.PreparedBindingId == "" {
		t.Fatalf("scenario preparation did not bind the canonical ready scenario: %+v", preparation)
	}
	if result.Observations != nil || result.ScenarioExecutionStatus != "" {
		t.Fatalf("preparation started or reported scenario execution: %+v", result)
	}

	retry := prepareExercise(t, harness, call)
	if retry.Blocker != nil || retry.ScenarioPreparation == nil || retry.ScenarioPreparation.PreparedBindingId == nil ||
		*retry.ScenarioPreparation.PreparedBindingId != *preparation.PreparedBindingId {
		t.Fatalf("exact retransmission did not retain the approved binding: %+v", retry)
	}
	call.Scenario.SuppliedInputs = []string{"speed=slow", "samples=first", "count=3", "samples=first"}
	changed := prepareExercise(t, harness, call)
	if changed.ScenarioPreparation != nil || changed.Blocker == nil || *changed.Blocker == "" {
		t.Fatalf("changed inputs reused the invocation's prepared binding: %+v", changed)
	}
}

func TestPrepareExerciseReportsFirstPreflightBlockerInModeledOrder(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "snapshot-13"}
	harness := startScenarioAdapter(t, writeScenarioModel(t, scenarioModelWithoutStart), scope)
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-13", RequestId: "request-45"}
	selection := resolveExerciseModel(t, harness, exchange, identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}, "model/system_model.sysml")
	if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		t.Fatalf("valid model entry was not bound before scenario preflight: %+v", selection)
	}

	result := prepareExercise(t, harness, scenarioPreparationCall(scope, exchange, selection.Bound.ModelEntry, "model/system_model.sysml", "Drive", nil))
	preparation := result.ScenarioPreparation
	if result.Blocker != nil || preparation == nil || preparation.Outcome != contracts.ScenarioPreparationOutcomeMissingInput || preparation.Reason == nil || *preparation.Reason != "missing input speed" || preparation.ResolvedScenario == nil || *preparation.ResolvedScenario != "ScenarioFixture::Drive" || preparation.PreparedBindingId != nil {
		t.Fatalf("preflight did not report the missing input before missing start behaviour: %+v", result)
	}
}

func TestPrepareExerciseReportsMissingStartBehaviourAfterInputs(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "snapshot-14"}
	harness := startScenarioAdapter(t, writeScenarioModel(t, scenarioModelWithoutStart), scope)
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-14", RequestId: "request-46"}
	selection := resolveExerciseModel(t, harness, exchange, identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}, "model/system_model.sysml")
	if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		t.Fatalf("valid model entry was not bound before scenario preflight: %+v", selection)
	}

	result := prepareExercise(t, harness, scenarioPreparationCall(scope, exchange, selection.Bound.ModelEntry, "model/system_model.sysml", "Drive", []string{"speed=slow", "count=3"}))
	preparation := result.ScenarioPreparation
	if result.Blocker != nil || preparation == nil || preparation.Outcome != contracts.ScenarioPreparationOutcomeMissingStartBehaviour || preparation.Reason == nil || *preparation.Reason != "missing start action" || preparation.ResolvedScenario == nil || *preparation.ResolvedScenario != "ScenarioFixture::Drive" || preparation.PreparedBindingId != nil {
		t.Fatalf("preflight did not report the missing start action after valid inputs: %+v", result)
	}
}

func TestPrepareExerciseReportsUnresolvedScenarioWithoutBinding(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "snapshot-17"}
	harness := startScenarioAdapter(t, writeScenarioModel(t, scenarioModelWithStart), scope)
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-17", RequestId: "request-49"}
	selection := resolveExerciseModel(t, harness, exchange, identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}, "model/system_model.sysml")
	if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		t.Fatalf("valid model entry was not bound before scenario preflight: %+v", selection)
	}

	result := prepareExercise(t, harness, scenarioPreparationCall(scope, exchange, selection.Bound.ModelEntry, "model/system_model.sysml", "Missing", []string{"speed=slow", "count=3"}))
	preparation := result.ScenarioPreparation
	if result.Blocker != nil || preparation == nil || preparation.Outcome != contracts.ScenarioPreparationOutcomeUnresolvedScenario || preparation.Reason == nil || *preparation.Reason != "no scenario Missing" || preparation.ResolvedScenario != nil || preparation.PreparedBindingId != nil {
		t.Fatalf("unresolved scenario did not return its authoritative reason without a binding: %+v", result)
	}
}

func TestResolveExerciseModelRejectsUnauthenticatedAndUnconfinedSelections(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "snapshot-15"}
	harness := startScenarioAdapter(t, writeScenarioModel(t, scenarioModelWithStart), scope)
	for _, test := range []struct {
		name   string
		caller identity.AuthenticatedCaller
		key    string
	}{
		{
			name: "wrong project",
			caller: identity.AuthenticatedCaller{
				PrincipalId: "engineer-8", ProjectId: "other-project", Role: identity.CallerRoleEngineer,
			},
			key: "model/system_model.sysml",
		},
		{
			name: "agent role",
			caller: identity.AuthenticatedCaller{
				PrincipalId: "agent-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleAgent,
			},
			key: "model/system_model.sysml",
		},
		{
			name: "path traversal",
			caller: identity.AuthenticatedCaller{
				PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
			},
			key: "../outside.sysml",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			exchange := contracts.EvidenceExchange{InvocationId: "invocation-" + test.name, RequestId: "request-47"}
			result := resolveExerciseModel(t, harness, exchange, test.caller, test.key)
			if result.Exchange != exchange || result.Blocker == nil || *result.Blocker == "" || result.Bound != nil || result.ReadFailure != nil {
				t.Fatalf("invalid model selection did not return a reason without a binding: %+v", result)
			}
		})
	}
}

func TestPrepareExerciseRejectsInvalidTypedInputWithoutBinding(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "scenario-project", SnapshotId: "snapshot-16"}
	harness := startScenarioAdapter(t, writeScenarioModel(t, scenarioModelWithStart), scope)
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-16", RequestId: "request-48"}
	selection := resolveExerciseModel(t, harness, exchange, identity.AuthenticatedCaller{
		PrincipalId: "engineer-8", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer,
	}, "model/system_model.sysml")
	if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		t.Fatalf("valid model entry was not bound before scenario preflight: %+v", selection)
	}

	result := prepareExercise(t, harness, scenarioPreparationCall(scope, exchange, selection.Bound.ModelEntry, "model/system_model.sysml", "Drive", []string{"speed=slow", "count=not-an-integer"}))
	if result.ScenarioPreparation != nil || result.Blocker == nil || *result.Blocker == "" {
		t.Fatalf("invalid integer input was accepted or bound: %+v", result)
	}
}

type scenarioAdapterHarness struct {
	ctx                context.Context
	resolveRequests    chan<- *contracts.ScenarioModelResolutionCall
	resolvedSelections <-chan *contracts.ModelSelectionResolutionResult
	requests           chan<- contracts.ModelEvidenceCall
	results            <-chan contracts.ModelEvidenceResult
}

func startScenarioAdapter(t *testing.T, root string, scope contracts.EvidenceScope) scenarioAdapterHarness {
	t.Helper()
	return startScenarioAdapterWithWorker(t, root, scope, nil)
}

func startScenarioAdapterWithWorker(t *testing.T, root string, scope contracts.EvidenceScope, worker modeladapter.ScenarioWorker) scenarioAdapterHarness {
	t.Helper()
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("find pinned OpenSysML CLI: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	resolveRequests := make(chan *contracts.ScenarioModelResolutionCall)
	resolvedSelections := make(chan *contracts.ModelSelectionResolutionResult)
	requests := make(chan contracts.ModelEvidenceCall)
	results := make(chan contracts.ModelEvidenceResult)
	done := make(chan error, 1)
	adapter := &modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root, ScenarioWorker: worker}
	go func() {
		done <- adapter.Run(ctx, contracts.ModelEvidencePort{
			ResolveExerciseModel: resolveRequests,
			ResolvedSelection:    resolvedSelections,
			Request:              requests,
			Result:               results,
		})
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("model adapter did not stop after cancellation")
		}
	})
	return scenarioAdapterHarness{ctx: ctx, resolveRequests: resolveRequests, resolvedSelections: resolvedSelections, requests: requests, results: results}
}

func resolveExerciseModel(t *testing.T, harness scenarioAdapterHarness, exchange contracts.EvidenceExchange, caller identity.AuthenticatedCaller, modelKey string) contracts.ModelSelectionResolutionResult {
	t.Helper()
	call := &contracts.ScenarioModelResolutionCall{Exchange: exchange, Caller: caller, ModelKey: modelKey}
	select {
	case harness.resolveRequests <- call:
	case <-harness.ctx.Done():
		t.Fatalf("send exercise model resolution: %v", harness.ctx.Err())
	case <-time.After(5 * time.Second):
		t.Fatal("model adapter did not receive exercise model resolution")
	}
	select {
	case result := <-harness.resolvedSelections:
		if result == nil {
			t.Fatal("model adapter returned a nil exercise model resolution")
		}
		return *result
	case <-harness.ctx.Done():
		t.Fatalf("receive exercise model resolution: %v", harness.ctx.Err())
	case <-time.After(5 * time.Second):
		t.Fatal("model adapter did not return exercise model resolution")
	}
	return contracts.ModelSelectionResolutionResult{}
}

func prepareExercise(t *testing.T, harness scenarioAdapterHarness, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	t.Helper()
	select {
	case harness.requests <- call:
	case <-harness.ctx.Done():
		t.Fatalf("send scenario preparation: %v", harness.ctx.Err())
	case <-time.After(5 * time.Second):
		t.Fatal("model adapter did not receive scenario preparation")
	}
	select {
	case result := <-harness.results:
		return result
	case <-harness.ctx.Done():
		t.Fatalf("receive scenario preparation: %v", harness.ctx.Err())
	case <-time.After(5 * time.Second):
		t.Fatal("model adapter did not return scenario preparation")
	}
	return contracts.ModelEvidenceResult{}
}

func scenarioPreparationCall(scope contracts.EvidenceScope, exchange contracts.EvidenceExchange, entry, modelKey, scenarioKey string, inputs []string) contracts.ModelEvidenceCall {
	exchange.RequestId += "-prepare"
	return contracts.ModelEvidenceCall{
		Scope:      scope,
		Exchange:   &exchange,
		ModelEntry: entry,
		Operation:  contracts.ModelEvidenceOperationPrepareExercise,
		Scenario: &contracts.ScenarioRequest{
			ModelKey:       modelKey,
			ScenarioKey:    scenarioKey,
			SuppliedInputs: inputs,
		},
	}
}

func writeScenarioModel(t *testing.T, contents string) string {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "model", "system_model.sysml")
	if err := os.MkdirAll(filepath.Dir(entry), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

const scenarioModelWithStart = `package ScenarioFixture {
    private import ScalarValues::String;
    private import ScalarValues::Integer;
    action def Begin;
    action def Drive {
        in attribute speed : String;
        in attribute count : Integer;
        in attribute samples : String[*] ordered nonunique;
        first start;
        then action begin : Begin;
    }
}
`

const scenarioModelWithoutStart = `package ScenarioFixture {
    private import ScalarValues::String;
    private import ScalarValues::Integer;
    action def Drive {
        in attribute speed : String;
        in attribute count : Integer;
        first start;
    }
}
`
