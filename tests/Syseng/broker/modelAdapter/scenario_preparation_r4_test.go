package modeladapter_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestR4UnrelatedUnprojectableActionUsageDoesNotBlockDrive(t *testing.T) {
	scope := r3Scope("mixed-projection")
	h := startR3Adapter(t, writeR3Model(t, r4MixedProjectionModel), scope, r3PinnedSysML(t))

	t.Run("requested definition", func(t *testing.T) {
		resolution := contracts.EvidenceExchange{InvocationId: "mixed-drive", RequestId: "resolve"}
		selection := resolveR3Model(t, h, resolution)
		if selection.Bound == nil {
			t.Fatalf("confined model entry was not bound: %+v", selection)
		}
		preparation := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
		result := prepareR3Scenario(t, h, r3Preparation(scope, preparation, selection.Bound.ModelEntry, "ReviewFixture::Drive", nil))
		if result.Blocker != nil || result.ScenarioPreparation == nil || result.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady || result.ScenarioPreparation.ResolvedScenario == nil || *result.ScenarioPreparation.ResolvedScenario != "ReviewFixture::Drive" || result.ScenarioPreparation.PreparedBindingId == nil {
			t.Fatalf("unrelated action usage blocked the requested valid scenario: result=%+v preparation=%s", result, preparationSummary(result))
		}
	})

	t.Run("requested malformed usage", func(t *testing.T) {
		resolution := contracts.EvidenceExchange{InvocationId: "mixed-unrelated", RequestId: "resolve"}
		selection := resolveR3Model(t, h, resolution)
		if selection.Bound == nil {
			t.Fatalf("confined model entry was not bound: %+v", selection)
		}
		preparation := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
		result := prepareR3Scenario(t, h, r3Preparation(scope, preparation, selection.Bound.ModelEntry, "ReviewFixture::unrelated", nil))
		if result.ScenarioPreparation != nil || result.Blocker == nil || *result.Blocker == "" {
			t.Fatalf("requested unprojectable action usage was not an execution blocker: result=%+v preparation=%s", result, preparationSummary(result))
		}
	})
}

func TestR4SelectedActionUsageUsesItsEffectiveInputs(t *testing.T) {
	scope := r3Scope("usage-inputs")
	h := startR3Adapter(t, writeR3Model(t, r4UsageProjectionModel), scope, r3PinnedSysML(t))
	cases := []struct {
		name       string
		invocation string
		inputs     []string
		outcome    contracts.ScenarioPreparationOutcome
		blocker    bool
	}{
		{name: "missing required inout counter", invocation: "usage-inputs-missing", outcome: contracts.ScenarioPreparationOutcomeMissingInput},
		{name: "valid inout counter", invocation: "usage-inputs-valid", inputs: []string{"counter=7"}, outcome: contracts.ScenarioPreparationOutcomeReady},
		{name: "pure output is not an input", invocation: "usage-inputs-output", inputs: []string{"counter=7", "result=8"}, blocker: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			invocation := test.invocation
			resolution := contracts.EvidenceExchange{InvocationId: invocation, RequestId: "resolve"}
			selection := resolveR3Model(t, h, resolution)
			if selection.Blocker != nil || selection.ReadFailure != nil || selection.Bound == nil {
				t.Fatalf("model entry was not bound before projection: %+v", selection)
			}
			preparation := contracts.EvidenceExchange{InvocationId: invocation, RequestId: "prepare"}
			result := prepareR3Scenario(t, h, r3Preparation(scope, preparation, selection.Bound.ModelEntry, "UsageProjection::selected", test.inputs))
			if test.blocker {
				if result.ScenarioPreparation != nil || result.Blocker == nil || *result.Blocker == "" {
					t.Fatalf("pure output was accepted as a supplied input: result=%+v preparation=%s", result, preparationSummary(result))
				}
				return
			}
			if result.Blocker != nil || result.ScenarioPreparation == nil || result.ScenarioPreparation.Outcome != test.outcome {
				t.Fatalf("selected ActionUsage did not produce %s: result=%+v preparation=%s", test.outcome, result, preparationSummary(result))
			}
			if test.outcome == contracts.ScenarioPreparationOutcomeMissingInput && (result.ScenarioPreparation.Reason == nil || *result.ScenarioPreparation.Reason != "missing input counter" || result.ScenarioPreparation.PreparedBindingId != nil) {
				t.Fatalf("missing counter did not remain an unbound refusal: %+v", *result.ScenarioPreparation)
			}
			if test.outcome == contracts.ScenarioPreparationOutcomeReady && (result.ScenarioPreparation.ResolvedScenario == nil || *result.ScenarioPreparation.ResolvedScenario != "UsageProjection::selected" || result.ScenarioPreparation.PreparedBindingId == nil || result.Observations != nil || result.ScenarioExecutionStatus != "") {
				t.Fatalf("selected usage did not use its own canonical identity and inherited start behavior: result=%+v preparation=%s", result, preparationSummary(result))
			}
		})
	}
}

func TestR4ByteIdenticalRoundTripKeepsExistingPreparation(t *testing.T) {
	scope := r3Scope("request-roundtrip")
	h := startR3Adapter(t, writeR3Model(t, r3ScenarioModel), scope, r3PinnedSysML(t))
	resolution := contracts.EvidenceExchange{InvocationId: "request-roundtrip", RequestId: "resolve"}
	selection := resolveR3Model(t, h, resolution)
	if selection.Bound == nil {
		t.Fatalf("model selection was not bound: %+v", selection)
	}
	preparation := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare"}
	call := r3Preparation(scope, preparation, selection.Bound.ModelEntry, "Drive", nil)
	first := prepareR3Scenario(t, h, call)
	if first.Blocker != nil || first.ScenarioPreparation == nil || first.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady || first.ScenarioPreparation.PreparedBindingId == nil {
		t.Fatalf("scenario did not produce its first binding: result=%+v preparation=%s", first, preparationSummary(first))
	}

	wire, err := json.Marshal(call)
	if err != nil {
		t.Fatal(err)
	}
	var replay contracts.ModelEvidenceCall
	if err := json.Unmarshal(wire, &replay); err != nil {
		t.Fatal(err)
	}
	replayedWire, err := json.Marshal(replay)
	if err != nil || !bytes.Equal(wire, replayedWire) {
		t.Fatalf("round-tripped preparation changed its wire payload: before=%s after=%s err=%v", wire, replayedWire, err)
	}
	if replay.Scenario == nil || replay.Scenario.SuppliedInputs == nil {
		t.Fatal("round-tripped empty modelvalue list did not retain the provider's nonnil representation")
	}
	retry := prepareR3Scenario(t, h, replay)
	if retry.Blocker != nil || retry.ScenarioPreparation == nil || retry.ScenarioPreparation.PreparedBindingId == nil || *retry.ScenarioPreparation.PreparedBindingId != *first.ScenarioPreparation.PreparedBindingId {
		t.Fatalf("wire-identical retransmission did not retain its binding: result=%+v preparation=%s", retry, preparationSummary(retry))
	}

	changedExchange := contracts.EvidenceExchange{InvocationId: resolution.InvocationId, RequestId: "prepare-again"}
	changedExchangeCall := r3Preparation(scope, changedExchange, selection.Bound.ModelEntry, "Drive", nil)
	changedExchangeResult := prepareR3Scenario(t, h, changedExchangeCall)
	if changedExchangeResult.ScenarioPreparation != nil || changedExchangeResult.Blocker == nil || *changedExchangeResult.Blocker == "" {
		t.Fatalf("second preparation exchange replaced the established binding: result=%+v", changedExchangeResult)
	}

	changedPayload := replay
	changedPayload.Scenario = &contracts.ScenarioRequest{ModelKey: "model/system_model.sysml", ScenarioKey: "Missing"}
	changedPayloadResult := prepareR3Scenario(t, h, changedPayload)
	if changedPayloadResult.ScenarioPreparation != nil || changedPayloadResult.Blocker == nil || *changedPayloadResult.Blocker == "" {
		t.Fatalf("changed payload replaced the binding under the established request ID: result=%+v", changedPayloadResult)
	}

	wrongScope := replay
	wrongScope.Scope = contracts.EvidenceScope{ProjectId: "other", SnapshotId: scope.SnapshotId}
	wrongScopeResult := prepareR3Scenario(t, h, wrongScope)
	if wrongScopeResult.ScenarioPreparation != nil || wrongScopeResult.Blocker == nil || *wrongScopeResult.Blocker == "" {
		t.Fatalf("cross-scope retransmission reused the binding: result=%+v", wrongScopeResult)
	}
	wrongInvocation := replay
	wrongExchange := contracts.EvidenceExchange{InvocationId: "other-invocation", RequestId: "prepare"}
	wrongInvocation.Exchange = &wrongExchange
	wrongInvocationResult := prepareR3Scenario(t, h, wrongInvocation)
	if wrongInvocationResult.ScenarioPreparation != nil || wrongInvocationResult.Blocker == nil || *wrongInvocationResult.Blocker == "" {
		t.Fatalf("cross-invocation retransmission reused the binding: result=%+v", wrongInvocationResult)
	}
}

const r4MixedProjectionModel = `package ReviewFixture {
    action unrelated;
    action def Begin;
    action def Drive {
        first start;
        then action begin : Begin;
    }
}
`

const r4UsageProjectionModel = `package UsageProjection {
    private import ScalarValues::*;
    action def Begin;
    action def Drive {
        first start;
        then action begin : Begin;
    }
    action selected : Drive {
        inout attribute counter : Integer;
        out attribute result : Integer;
    }
}
`
