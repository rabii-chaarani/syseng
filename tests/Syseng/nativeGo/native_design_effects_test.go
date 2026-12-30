//go:build darwin && arm64 && syseng_native_go_test

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNativeDesignEffects(t *testing.T) {
	inputs := nativeGoInputsFor(t, false, false)
	root := t.TempDir()
	_, snapshots := nativeGoMakeSnapshots(t, inputs, filepath.Join(root, "snapshots"))
	binary := nativeGoBuildSyseng(t, inputs, filepath.Join(root, "syseng"))
	for _, scenario := range []struct {
		name        string
		enabled     bool
		allowDesign bool
		permits     bool
	}{
		{"off-mixed-config", false, true, true},
		{"denied", true, true, false},
		{"allowed", true, true, true},
	} {
		scenario := scenario
		t.Run(scenario.name, func(t *testing.T) {
			caseRoot := filepath.Join(root, scenario.name)
			if err := os.Mkdir(caseRoot, 0o700); err != nil {
				t.Fatal(err)
			}
			config := nativeGoHostConfig(t, inputs, caseRoot, snapshots)
			if scenario.allowDesign {
				nativeGoAddDesignPolicy(config, scenario.permits)
			}
			configPath := filepath.Join(caseRoot, "native.json")
			writeNativeGoConfig(t, configPath, config, nil)
			env := map[string]string{}
			if scenario.enabled {
				env["SYSENG_ENABLE_NATIVE_DESIGN"] = "1"
			}
			client := startNativeGoHost(t, binary, caseRoot, configPath, env)
			tools, err := client.initialize()
			if err != nil {
				t.Fatal(err)
			}
			_, designDiscovered := tools[nativeGoDesign]
			if scenario.enabled != designDiscovered {
				t.Fatalf("design discovery=%t with feature enabled=%t; tools=%v", designDiscovered, scenario.enabled, tools)
			}
			if scenario.name == "off-mixed-config" {
				nativeGoDisabledDesign(t, client, tools)
				if err := client.close(); err != nil {
					t.Fatalf("close native host: %v", err)
				}
				return
			}
			before := nativeGoSQLiteTables(t, config["RecordsPath"].(string))
			frame := mustNativeGoCall(t, client, nativeGoDesign, map[string]any{
				"problemInput": map[string]any{"text": "Design a passive airflow monitor."},
			})
			if !scenario.enabled {
				nativeGoNoReply(t, frame)
			} else if scenario.permits {
				result := nativeGoResultContent(t, frame)
				if !jsonEqual(result, map[string]any{"outcome": "question", "reason": "required needs information is missing"}) {
					t.Fatalf("permitted design result = %v", result)
				}
			} else {
				nativeGoNoReply(t, frame)
			}
			if after := nativeGoSQLiteTables(t, config["RecordsPath"].(string)); !reflect.DeepEqual(after, before) {
				t.Fatalf("design attempt changed project Records: before=%v after=%v", before, after)
			}
			if err := client.close(); err != nil {
				t.Fatal(err)
			}
			verifyNativeGoDesignEvents(t, nativeGoHostEvents(t, client.logPath), scenario.enabled && scenario.permits)
		})
	}
}

func verifyNativeGoDesignEvents(t *testing.T, events []map[string]any, permitted bool) {
	t.Helper()
	roles := map[string]any{}
	var owners, observations, writes []map[string]any
	for _, event := range events {
		if role, ok := event["sysengNativeRole"].(string); ok {
			roles[role] = event["peerPid"]
		}
		if _, ok := event["sysengNativeDesign"]; ok {
			owners = append(owners, event)
		}
		if observation, ok := event["sysengObservation"].(map[string]any); ok {
			observations = append(observations, observation)
		}
		if _, ok := event["sysengNativeWrite"]; ok {
			writes = append(writes, event)
		}
	}
	if roles["host"] == nil || roles["adapter"] == nil || reflect.DeepEqual(roles["host"], roles["adapter"]) {
		t.Fatalf("native roles were not separated: %v", roles)
	}
	if len(observations) != 1 {
		t.Fatalf("observations = %v", observations)
	}
	attempt, ok := observations[0]["attemptId"].(string)
	if !ok {
		t.Fatalf("native observation has no string attempt ID: %v", observations[0])
	}
	paired, err := nativeGoMatchingObservation(events, attempt)
	if err != nil || !jsonEqual(paired, observations[0]) {
		t.Fatalf("native observation did not pair exactly once to %q: %v %v", attempt, paired, err)
	}
	var attemptFields []any
	if err := json.Unmarshal([]byte(attempt), &attemptFields); err != nil || len(attemptFields) < 2 || attemptFields[1] != "3" {
		t.Fatalf("native attempt identity = %q (%v)", attempt, err)
	}
	if !permitted {
		decision, hasDecision := observations[0]["decision"].(string)
		outcomes, hasOutcomes := observations[0]["effectOutcomes"].([]any)
		if len(owners) != 0 || len(writes) != 0 || !hasDecision || decision == "passed" || !hasOutcomes || len(outcomes) != 0 {
			t.Fatalf("denied call emitted an owner or effect: events=%v observations=%v writes=%v", events, observations, writes)
		}
		return
	}
	if len(owners) != 1 || len(writes) != 1 {
		t.Fatalf("permitted call owner/writes = %v/%v", owners, writes)
	}
	owner := owners[0]
	if owner["initialState"] != "awaitingSubmission" || owner["finalState"] != "inputRequired" || owner["operation"] != nativeGoDesign {
		t.Fatalf("unexpected owner transition: %v", owner)
	}
	problem := struct {
		ProblemInput struct {
			Text string   `json:"text"`
			Refs []string `json:"supportingMaterialReferences"`
		} `json:"problemInput"`
	}{}
	problem.ProblemInput.Text = "Design a passive airflow monitor."
	problem.ProblemInput.Refs = []string{}
	canonical, err := json.Marshal(problem)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(append(append([]byte(nativeGoDesign), 0), canonical...))
	if owner["fingerprint"] != hex.EncodeToString(digest[:]) {
		t.Fatalf("owner fingerprint = %v", owner["fingerprint"])
	}
	if owner["principal"] != "native-agent" || owner["project"] != "native-source" || owner["role"] != "agent" {
		t.Fatalf("owner identity = %v", owner)
	}
	write := writes[0]
	invocationID, hasInvocation := owner["invocationId"].(string)
	attemptID, hasAttempt := owner["attemptId"].(string)
	if !hasInvocation || invocationID == "" || !hasAttempt || attemptID == "" || invocationID != write["invocationId"] || attemptID != write["attemptId"] || attemptID != observations[0]["attemptId"] {
		t.Fatalf("owner/write/observation pairing differs: %v %v %v", owner, write, observations[0])
	}
	if write["sysengNativeWrite"] != "confirmed" || !jsonEqual(observations[0]["effectOutcomes"], []any{"effect produced"}) {
		t.Fatalf("permitted effect was not confirmed: %v %v", write, observations[0])
	}
}
