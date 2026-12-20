package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAcceptanceProjection(t *testing.T) {
	t.Setenv("SYSENG_ACCEPTANCE", "1")
	const pin = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
	task := useCaseTaskFixture([]string{"VC-UC09-01", "VC-UC09-02"})
	task["group"] = "CodeEvidence"
	task["model"] = []string{"SysengUC09::TraceAFunctionOrModelAction", "SysengUC09Lifecycle::UC09InvocationLifecycle", "SysengUC09Workflow::TraceSelectionWorkflow", "SysengCodeEvidence::CodeEvidence", "SysengBrokerArchitecture::LocalBroker::codeEvidence"}
	tests := []map[string]any{}
	for i, name := range []string{"VerifyBidirectionalFunctionActionTraces", "VerifyTraceSelectionAndCorrespondenceGaps"} {
		id := []string{"VC-UC09-01", "VC-UC09-02"}[i]
		v := verificationCaseFixture(id)
		v["useCase"] = "UC09"
		v["verificationCase"] = "SysengUC09Verification::" + name
		v["verifies"] = []string{"R-" + strings.TrimPrefix(id, "VC-")}
		tests = append(tests, v)
	}
	input, _ := json.Marshal(map[string]any{"plan": map[string]any{"modelRevision": pin, "tasks": map[string]any{"CodeEvidence.UC09": task}}, "scaffold": scaffoldFixture(pin, tests)})
	data, err := projectRequest(input)
	if err != nil {
		t.Fatal(err)
	}
	var rows map[string]map[string]json.RawMessage
	if err = json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	green, red := rows["CodeEvidence.UC09"], rows["CodeEvidence.UC09.red"]
	for _, key := range []string{"expectedBehavior", "acceptanceCriteria", "acceptanceId"} {
		if len(green[key]) == 0 || string(green[key]) != string(red[key]) {
			t.Errorf("missing or divergent %s", key)
		}
	}
	if !strings.Contains(string(green["acceptanceCriteria"]), "exactly its established model actions") {
		t.Error("missing approved UC09 pass condition")
	}
}
