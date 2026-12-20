package main

import (
	"encoding/json"
	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
	"strings"
	"testing"
)

func TestGeneratedPlanJSONIncludesBehaviorObligations(t *testing.T) {
	plan := generatedPlan{BehaviorObligations: []discovery.Obligation{{
		ID: "Behavior.VC-UC02-01", Parent: "Planning.UC02", Owner: "Syseng.broker.planning",
		Outcome: "Verify model case ModelCaseOne.", Cases: []string{"VC-UC02-01"},
	}}}
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"behaviorObligations"`) || !strings.Contains(string(data), `"Behavior.VC-UC02-01"`) {
		t.Fatalf("generated plan omitted behavior obligations: %s", data)
	}
	var decoded struct {
		BehaviorObligations []discovery.Obligation `json:"behaviorObligations"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.BehaviorObligations) != 1 || decoded.BehaviorObligations[0].Parent != "Planning.UC02" {
		t.Fatalf("behavior obligation JSON fields are not compatible: %#v", decoded.BehaviorObligations)
	}
}
