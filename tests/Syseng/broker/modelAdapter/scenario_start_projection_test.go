package modeladapter_test

import (
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestScenarioPreparationUsesEffectiveStart(t *testing.T) {
	for _, test := range []struct {
		name, model, scenario string
	}{
		{"usage-owned", `package LocalStart {
    action def Begin;
    action def Drive;
    action selected : Drive {
        first start;
        then action begin : Begin;
    }
}`, "LocalStart::selected"},
		{"inherited", `package InheritedStart {
    action def Begin;
    action def Base {
        first start;
        then action begin : Begin;
    }
    action def Drive :> Base;
}`, "InheritedStart::Drive"},
		{"owned start with inherited target", `package InheritedTarget {
    action def Begin;
    action def Base { action begin : Begin; }
    action selected : Base {
        first start;
        then begin;
    }
}`, "InheritedTarget::selected"},
		{"redefined start target", `package RedefinedTarget {
    action def Begin;
    action def Base {
        first start;
        then action begin : Begin;
    }
    action def Drive :> Base { action :>> begin; }
}`, "RedefinedTarget::Drive"},
		{"quoted short name with colon", `package ActionNames {
    action def Begin;
    action def 'drive::calibrate' {
        first start;
        then action begin : Begin;
    }
}`, "'drive::calibrate'"},
		{"feature-chain", `package OrdinaryFeatureChain {
    private import ScalarValues::*;
    part def ValueHolder {
        attribute count : Integer;
    }
    action def Drive {
        part source : ValueHolder;
        out attribute result : Integer;
        first start;
        then action begin { assign result := source.count; }
        then done;
    }
}`, "OrdinaryFeatureChain::Drive"},
		{"timed-start", `package TimedStart {
    action def Drive {
        first start;
        then accept after 1 [SI::s];
        then action begin;
        then done;
    }
}`, "TimedStart::Drive"},
		{"decision", `package DecisionStart {
    action def Drive {
        first start;
        then decide;
            if true then begin;
            else skip;
        action begin;
        then done;
        action skip;
        then done;
    }
}`, "DecisionStart::Drive"},
		{"untyped action with authored start", `package UntypedStart {
    action selected {
        first start;
        then action begin;
        then done;
    }
}`, "UntypedStart::selected"},
		{"default-input supplies required input", `package DefaultInput {
    private import ScalarValues::*;
    action def Drive {
        in attribute count : Integer default := 7;
        out attribute result : Integer;
        first start;
        then action begin { assign result := count; }
        then done;
    }
}`, "DefaultInput::Drive"},
		{"default-list supplies required input", `package DefaultList {
    private import ScalarValues::*;
    action def Drive {
        in attribute values : Integer[2] ordered default := (7, 8);
        first start;
        then action begin;
        then done;
    }
}`, "DefaultList::Drive"},
	} {
		t.Run(test.name, func(t *testing.T) {
			scope := r3Scope(test.name)
			h := startR3Adapter(t, writeR3Model(t, test.model), scope, r3PinnedSysML(t))
			resolution := contracts.EvidenceExchange{InvocationId: test.name, RequestId: "resolve"}
			selection := resolveR3Model(t, h, resolution)
			if selection.Bound == nil {
				t.Fatalf("model was not bound: %+v", selection)
			}
			preparation := contracts.EvidenceExchange{InvocationId: test.name, RequestId: "prepare"}
			result := prepareR3Scenario(t, h, r3Preparation(scope, preparation, selection.Bound.ModelEntry, test.scenario, nil))
			if result.Blocker != nil || result.ScenarioPreparation == nil || result.ScenarioPreparation.Outcome != contracts.ScenarioPreparationOutcomeReady || result.ScenarioPreparation.PreparedBindingId == nil {
				t.Fatalf("scenario did not bind its effective start: result=%+v preparation=%s", result, preparationSummary(result))
			}
			if result.Observations != nil || result.ScenarioExecutionStatus != "" {
				t.Fatalf("preparation started the scenario: %+v", result)
			}
		})
	}
}
