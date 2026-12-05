package modeladapter_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestR3ResolutionBindsMetadataWithoutOpenSysML(t *testing.T) {
	scope := r3Scope("metadata-only")
	root := writeR3Model(t, r3ScenarioModel)
	entry := filepath.Join(root, "model", "system_model.sysml")
	if err := os.Chmod(entry, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(entry, 0o600) })

	h := startR3Adapter(t, root, scope, "")
	exchange := contracts.EvidenceExchange{InvocationId: "metadata-only", RequestId: "resolve"}
	result := resolveR3Model(t, h, exchange)
	if result.Exchange != exchange || result.Blocker != nil || result.ReadFailure != nil || result.Bound == nil || result.Bound.Scope != scope || result.Bound.ModelEntry != "model/system_model.sysml" {
		t.Fatalf("metadata-only resolution did not bind the confined entry: %+v", result)
	}
}

func TestR3PreparationReportsSelectedEntryReadDenial(t *testing.T) {
	scope := r3Scope("unreadable")
	root := writeR3Model(t, r3ScenarioModel)
	entry := filepath.Join(root, "model", "system_model.sysml")
	h := startR3Adapter(t, root, scope, r3PinnedSysML(t))
	resolution := contracts.EvidenceExchange{InvocationId: "unreadable", RequestId: "resolve"}
	selection := resolveR3Model(t, h, resolution)
	if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		t.Fatalf("readable selected entry was not bound: %+v", selection)
	}
	if err := os.Chmod(entry, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(entry, 0o600) })

	preparationExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
	call := r3Preparation(scope, preparationExchange, selection.Bound.ModelEntry, "Drive", nil)
	result := prepareR3Scenario(t, h, call)
	if result.Scope != scope || result.Exchange == nil || *result.Exchange != preparationExchange || result.Blocker != nil || result.ScenarioPreparation == nil || result.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeUnreadableModel || result.ScenarioPreparation.Reason == nil || *result.ScenarioPreparation.Reason == "" || result.ScenarioPreparation.ResolvedScenario != nil || result.ScenarioPreparation.PreparedBindingId != nil || result.Observations != nil {
		t.Fatalf("selected-entry read denial was not reported as unreadableModel without a binding: result=%+v preparation=%s", result, preparationSummary(result))
	}
	retry := prepareR3Scenario(t, h, call)
	if retry.Blocker != nil || retry.ScenarioPreparation == nil || retry.ScenarioPreparation.Outcome != result.ScenarioPreparation.Outcome || retry.ScenarioPreparation.Reason == nil || *retry.ScenarioPreparation.Reason != *result.ScenarioPreparation.Reason || retry.ScenarioPreparation.PreparedBindingId != nil {
		t.Fatalf("exact unreadableModel retransmission did not preserve the original refusal: result=%+v preparation=%s", retry, preparationSummary(retry))
	}
}

func TestR3PreparationRequiresDistinctExchangeAndConsumesRefusal(t *testing.T) {
	t.Run("resolution-exchange-cannot-prepare", func(t *testing.T) {
		scope := r3Scope("exchange-reuse")
		h := startR3Adapter(t, writeR3Model(t, r3ScenarioModel), scope, r3PinnedSysML(t))
		resolution := contracts.EvidenceExchange{InvocationId: "exchange-reuse", RequestId: "resolve"}
		selection := resolveR3Model(t, h, resolution)
		if selection.Bound == nil {
			t.Fatalf("model selection was not bound: %+v", selection)
		}
		result := prepareR3Scenario(t, h, r3Preparation(scope, resolution, selection.Bound.ModelEntry, "Drive", nil))
		if result.ScenarioPreparation != nil || result.Blocker == nil || *result.Blocker == "" {
			t.Fatalf("resolution request exchange was reused for preparation: result=%+v preparation=%s", result, preparationSummary(result))
		}
	})

	t.Run("first-refusal-is-final", func(t *testing.T) {
		scope := r3Scope("refusal")
		root := writeR3Model(t, r3RequiredIntegerModel)
		h := startR3Adapter(t, root, scope, r3PinnedSysML(t))
		resolution := contracts.EvidenceExchange{InvocationId: "refusal", RequestId: "resolve"}
		selection := resolveR3Model(t, h, resolution)
		if selection.Bound == nil {
			t.Fatalf("model selection was not bound: %+v", selection)
		}
		preparationExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
		firstCall := r3Preparation(scope, preparationExchange, selection.Bound.ModelEntry, "Drive", nil)
		first := prepareR3Scenario(t, h, firstCall)
		if first.Blocker != nil || first.ScenarioPreparation == nil || first.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeMissingInput || first.ScenarioPreparation.PreparedBindingId != nil {
			t.Fatalf("missing required input was not the first authoritative refusal: %+v", first)
		}

		retry := prepareR3Scenario(t, h, firstCall)
		if retry.Blocker != nil || retry.ScenarioPreparation == nil || retry.ScenarioPreparation.Outcome != first.ScenarioPreparation.Outcome || retry.ScenarioPreparation.Reason == nil || *retry.ScenarioPreparation.Reason != *first.ScenarioPreparation.Reason || retry.ScenarioPreparation.PreparedBindingId != nil {
			t.Fatalf("exact preparation retransmission did not preserve the original refusal: %+v", retry)
		}
		changedPayload := r3Preparation(scope, preparationExchange, selection.Bound.ModelEntry, "Drive", []string{"count=7"})
		changed := prepareR3Scenario(t, h, changedPayload)
		if changed.ScenarioPreparation != nil || changed.Blocker == nil || *changed.Blocker == "" {
			t.Fatalf("changed payload replaced the first refusal under the same request ID: result=%+v preparation=%s", changed, preparationSummary(changed))
		}
		secondExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare-again"}
		second := prepareR3Scenario(t, h, r3Preparation(scope, secondExchange, selection.Bound.ModelEntry, "Drive", []string{"count=7"}))
		if second.ScenarioPreparation != nil || second.Blocker == nil || *second.Blocker == "" {
			t.Fatalf("new preparation request replaced the invocation's refusal: result=%+v preparation=%s", second, preparationSummary(second))
		}

		freshResolution := contracts.EvidenceExchange{InvocationId: "refusal-corrected", RequestId: "resolve"}
		freshSelection := resolveR3Model(t, h, freshResolution)
		if freshSelection.Bound == nil {
			t.Fatalf("fresh corrected invocation did not bind its model: %+v", freshSelection)
		}
		freshPreparation := contracts.EvidenceExchange{InvocationId: freshResolution.InvocationId, RequestId: "prepare"}
		fresh := prepareR3Scenario(t, h, r3Preparation(scope, freshPreparation, freshSelection.Bound.ModelEntry, "Drive", []string{"count=7"}))
		if fresh.Blocker != nil || fresh.ScenarioPreparation == nil || fresh.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady || fresh.ScenarioPreparation.PreparedBindingId == nil {
			t.Fatalf("fresh corrected invocation was not accepted: result=%+v preparation=%s", fresh, preparationSummary(fresh))
		}
	})
}

func TestR3ReadyRetransmissionKeepsOneBinding(t *testing.T) {
	scope := r3Scope("ready-replay")
	h := startR3Adapter(t, writeR3Model(t, r3ScenarioModel), scope, r3PinnedSysML(t))
	resolution := contracts.EvidenceExchange{InvocationId: "ready-replay", RequestId: "resolve"}
	selection := resolveR3Model(t, h, resolution)
	if selection.Bound == nil {
		t.Fatalf("model selection was not bound: %+v", selection)
	}
	preparationExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
	call := r3Preparation(scope, preparationExchange, selection.Bound.ModelEntry, "Drive", nil)
	first := prepareR3Scenario(t, h, call)
	if first.Blocker != nil || first.ScenarioPreparation == nil || first.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady || first.ScenarioPreparation.PreparedBindingId == nil {
		t.Fatalf("scenario did not produce its first binding: result=%+v preparation=%s", first, preparationSummary(first))
	}
	retry := prepareR3Scenario(t, h, call)
	if retry.Blocker != nil || retry.ScenarioPreparation == nil || retry.ScenarioPreparation.Outcome != first.ScenarioPreparation.Outcome || retry.ScenarioPreparation.PreparedBindingId == nil || *retry.ScenarioPreparation.PreparedBindingId != *first.ScenarioPreparation.PreparedBindingId {
		t.Fatalf("exact ready retransmission created or changed its binding: result=%+v preparation=%s", retry, preparationSummary(retry))
	}
	secondExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare-again"}
	second := prepareR3Scenario(t, h, r3Preparation(scope, secondExchange, selection.Bound.ModelEntry, "Drive", nil))
	if second.ScenarioPreparation != nil || second.Blocker == nil || *second.Blocker == "" {
		t.Fatalf("new preparation exchange replaced the invocation's ready binding: result=%+v preparation=%s", second, preparationSummary(second))
	}
}

func TestR3MissingPinnedProviderBlocksPreparationAfterBinding(t *testing.T) {
	scope := r3Scope("provider-fault")
	h := startR3Adapter(t, writeR3Model(t, r3ScenarioModel), scope, "")
	resolution := contracts.EvidenceExchange{InvocationId: "provider-fault", RequestId: "resolve"}
	selection := resolveR3Model(t, h, resolution)
	if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		t.Fatalf("provider availability changed metadata-only resolution: %+v", selection)
	}
	preparationExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
	result := prepareR3Scenario(t, h, r3Preparation(scope, preparationExchange, selection.Bound.ModelEntry, "Drive", nil))
	if result.Exchange == nil || *result.Exchange != preparationExchange || result.ScenarioPreparation != nil || result.Blocker == nil || *result.Blocker != "pinned OpenSysML executable is not configured" {
		t.Fatalf("missing provider did not fail as a preparation blocker: result=%+v preparation=%s", result, preparationSummary(result))
	}
}

func TestR3IncompleteActionUsageProjectionBlocksPreparation(t *testing.T) {
	scope := r3Scope("incomplete-projection")
	h := startR3Adapter(t, writeR3Model(t, r3UntypedActionUsageModel), scope, r3PinnedSysML(t))
	resolution := contracts.EvidenceExchange{InvocationId: "incomplete-projection", RequestId: "resolve"}
	selection := resolveR3Model(t, h, resolution)
	if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
		t.Fatalf("confined model entry was not bound before native projection: %+v", selection)
	}
	preparationExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
	result := prepareR3Scenario(t, h, r3Preparation(scope, preparationExchange, selection.Bound.ModelEntry, "ScenarioProjection::selected", nil))
	if result.Blocker == nil || *result.Blocker == "" || result.ScenarioPreparation != nil {
		t.Fatalf("incomplete native ActionUsage projection became an authoritative refusal: result=%+v preparation=%s", result, preparationSummary(result))
	}
}

func TestR3InoutIntegerCounterUsesNativeInputProjection(t *testing.T) {
	scope := r3Scope("inout")
	h := startR3Adapter(t, writeR3Model(t, r3InoutModel), scope, r3PinnedSysML(t))
	cases := []struct {
		name    string
		inputs  []string
		outcome contracts.ScenarioPreparationOutcome
		blocker bool
	}{
		{name: "valid counter", inputs: []string{"one=a", "two=a", "two=b", "unbounded=a", "counter=7"}, outcome: contracts.ScenarioPreparationOutcomeReady},
		{name: "missing counter", inputs: []string{"one=a", "two=a", "two=b", "unbounded=a"}, outcome: contracts.ScenarioPreparationOutcomeMissingInput},
		{name: "malformed integer", inputs: []string{"one=a", "two=a", "two=b", "unbounded=a", "counter=not-an-integer"}, blocker: true},
		{name: "pure output", inputs: []string{"one=a", "two=a", "two=b", "unbounded=a", "counter=7", "result=1"}, blocker: true},
	}
	for index, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			invocation := fmt.Sprintf("inout-%d", index)
			resolution := contracts.EvidenceExchange{InvocationId: invocation, RequestId: "resolve"}
			selection := resolveR3Model(t, h, resolution)
			if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
				t.Fatalf("inout model selection was not bound: %+v", selection)
			}
			preparationExchange := contracts.EvidenceExchange{InvocationId: invocation, RequestId: "prepare"}
			result := prepareR3Scenario(t, h, r3Preparation(scope, preparationExchange, selection.Bound.ModelEntry, "Drive", test.inputs))
			if test.blocker {
				if result.ScenarioPreparation != nil || result.Blocker == nil || *result.Blocker == "" {
					t.Fatalf("invalid native input projection was not blocked: result=%+v preparation=%s", result, preparationSummary(result))
				}
				return
			}
			if result.Blocker != nil || result.ScenarioPreparation == nil || result.ScenarioPreparation.Outcome != test.outcome {
				t.Fatalf("native inout input did not produce %s: result=%+v preparation=%s", test.outcome, result, preparationSummary(result))
			}
			if test.outcome == contracts.ScenarioPreparationOutcomeReady && (result.ScenarioPreparation.ResolvedScenario == nil || *result.ScenarioPreparation.ResolvedScenario != "NativeInputs::Drive" || result.ScenarioPreparation.PreparedBindingId == nil || result.Observations != nil || result.ScenarioExecutionStatus != "") {
				t.Fatalf("valid inout input did not produce an unstarted canonical binding: result=%+v preparation=%s", result, preparationSummary(result))
			}
		})
	}
}

func TestR3RetainsCanonicalUsageAndExactMultiplicity(t *testing.T) {
	scope := r3Scope("retained")
	h := startR3Adapter(t, writeR3Model(t, r3ScenarioModel), scope, r3PinnedSysML(t))

	t.Run("canonical-action-usage", func(t *testing.T) {
		resolution := contracts.EvidenceExchange{InvocationId: "usage", RequestId: "resolve"}
		selection := resolveR3Model(t, h, resolution)
		if selection.Bound == nil {
			t.Fatalf("model selection was not bound: %+v", selection)
		}
		preparation := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
		result := prepareR3Scenario(t, h, r3Preparation(scope, preparation, selection.Bound.ModelEntry, "ScenarioParity::selected", nil))
		if result.Blocker != nil || result.ScenarioPreparation == nil || result.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady || result.ScenarioPreparation.ResolvedScenario == nil || *result.ScenarioPreparation.ResolvedScenario != "ScenarioParity::selected" || result.ScenarioPreparation.PreparedBindingId == nil || result.Observations != nil {
			t.Fatalf("qualified ActionUsage did not produce its canonical, unstarted binding: result=%+v preparation=%s", result, preparationSummary(result))
		}
	})

	t.Run("exact-finite-input-count", func(t *testing.T) {
		resolution := contracts.EvidenceExchange{InvocationId: "finite-one", RequestId: "resolve"}
		selection := resolveR3Model(t, h, resolution)
		if selection.Bound == nil {
			t.Fatalf("model selection was not bound: %+v", selection)
		}
		preparation := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
		one := prepareR3Scenario(t, h, r3Preparation(scope, preparation, selection.Bound.ModelEntry, "Exact", []string{"samples=first"}))
		if one.Blocker != nil || one.ScenarioPreparation == nil || one.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeMissingInput || one.ScenarioPreparation.Reason == nil || *one.ScenarioPreparation.Reason != "missing input samples" || one.ScenarioPreparation.PreparedBindingId != nil {
			t.Fatalf("one String value satisfied String[2]: result=%+v preparation=%s", one, preparationSummary(one))
		}

		resolution = contracts.EvidenceExchange{InvocationId: "finite-two", RequestId: "resolve"}
		selection = resolveR3Model(t, h, resolution)
		if selection.Bound == nil {
			t.Fatalf("model selection was not bound: %+v", selection)
		}
		preparation = contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
		two := prepareR3Scenario(t, h, r3Preparation(scope, preparation, selection.Bound.ModelEntry, "Exact", []string{"samples=first", "samples=second"}))
		if two.Blocker != nil || two.ScenarioPreparation == nil || two.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady || two.ScenarioPreparation.PreparedBindingId == nil {
			t.Fatalf("two distinct String values did not satisfy String[2]: result=%+v preparation=%s", two, preparationSummary(two))
		}
	})
}

func writeR3Model(t *testing.T, contents string) string {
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

func preparationSummary(result contracts.ModelEvidenceResult) string {
	if result.ScenarioPreparation == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%+v", *result.ScenarioPreparation)
}

type r3AdapterHarness struct {
	ctx             context.Context
	modelRequests   chan<- *contracts.ScenarioModelResolutionCall
	selectionResult <-chan *contracts.ModelSelectionResolutionResult
	requests        chan<- contracts.ModelEvidenceCall
	results         <-chan contracts.ModelEvidenceResult
}

func startR3Adapter(t *testing.T, root string, scope contracts.EvidenceScope, sysml string) r3AdapterHarness {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	modelRequests := make(chan *contracts.ScenarioModelResolutionCall)
	selectionResult := make(chan *contracts.ModelSelectionResolutionResult)
	requests := make(chan contracts.ModelEvidenceCall)
	results := make(chan contracts.ModelEvidenceResult)
	done := make(chan error, 1)
	adapter := modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}
	go func() {
		done <- adapter.Run(ctx, contracts.ModelEvidencePort{
			ResolveExerciseModel: modelRequests,
			ResolvedSelection:    selectionResult,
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
	return r3AdapterHarness{ctx: ctx, modelRequests: modelRequests, selectionResult: selectionResult, requests: requests, results: results}
}

func resolveR3Model(t *testing.T, h r3AdapterHarness, exchange contracts.EvidenceExchange) contracts.ModelSelectionResolutionResult {
	t.Helper()
	call := &contracts.ScenarioModelResolutionCall{
		Exchange: exchange,
		Caller: identity.AuthenticatedCaller{
			PrincipalId: "engineer", ProjectId: "project", Role: identity.CallerRoleEngineer,
		},
		ModelKey: "model/system_model.sysml",
	}
	select {
	case h.modelRequests <- call:
	case <-h.ctx.Done():
		t.Fatalf("send exercise model resolution: %v", h.ctx.Err())
	case <-time.After(2 * time.Second):
		t.Fatal("model adapter did not receive exercise model resolution")
	}
	select {
	case result := <-h.selectionResult:
		if result == nil {
			t.Fatal("model adapter returned a nil exercise model resolution")
		}
		return *result
	case <-h.ctx.Done():
		t.Fatalf("receive exercise model resolution: %v", h.ctx.Err())
	case <-time.After(5 * time.Second):
		t.Fatal("model adapter did not return exercise model resolution")
	}
	return contracts.ModelSelectionResolutionResult{}
}

func prepareR3Scenario(t *testing.T, h r3AdapterHarness, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	t.Helper()
	select {
	case h.requests <- call:
	case <-h.ctx.Done():
		t.Fatalf("send scenario preparation: %v", h.ctx.Err())
	case <-time.After(2 * time.Second):
		t.Fatal("model adapter did not receive scenario preparation")
	}
	select {
	case result := <-h.results:
		return result
	case <-h.ctx.Done():
		t.Fatalf("receive scenario preparation: %v", h.ctx.Err())
	case <-time.After(5 * time.Second):
		t.Fatal("model adapter did not return scenario preparation")
	}
	return contracts.ModelEvidenceResult{}
}

func r3Preparation(scope contracts.EvidenceScope, exchange contracts.EvidenceExchange, entry, scenario string, inputs []string) contracts.ModelEvidenceCall {
	return contracts.ModelEvidenceCall{
		Scope:      scope,
		Exchange:   &exchange,
		ModelEntry: entry,
		Operation:  contracts.ModelEvidenceOperationPrepareExercise,
		Scenario: &contracts.ScenarioRequest{
			ModelKey:       "model/system_model.sysml",
			ScenarioKey:    scenario,
			SuppliedInputs: inputs,
		},
	}
}

func r3Scope(snapshot string) contracts.EvidenceScope {
	return contracts.EvidenceScope{ProjectId: "project", SnapshotId: snapshot}
}

func r3PinnedSysML(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("find pinned OpenSysML CLI: %v", err)
	}
	return path
}

const r3RequiredIntegerModel = `package ScenarioR3 {
    private import ScalarValues::*;
    action def Begin;
    action def Drive {
        in attribute count : Integer;
        first start;
        then action begin : Begin;
    }
}
`

const r3InoutModel = `package NativeInputs {
    private import ScalarValues::*;
    action def Begin;
    action def Drive {
        in attribute one : String[1];
        in attribute two : String[2];
        in attribute optional : String[0..1];
        in attribute unbounded : String[1..*] ordered nonunique;
        inout attribute counter : Integer;
        out attribute result : Integer;
        first start;
        then action begin : Begin;
    }
}
`

const r3ScenarioModel = `package ScenarioParity {
    private import ScalarValues::String;
    action def Begin;
    action def Drive {
        first start;
        then action begin : Begin;
    }
    action selected : Drive;
    action def Exact {
        in attribute samples : String[2] ordered nonunique;
        first start;
        then action begin : Begin;
    }
}
`

const r3UntypedActionUsageModel = `package ScenarioProjection {
    action selected;
}
`
